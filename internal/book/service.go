package book

import (
	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	Create(req CreateRequest) (*Response, *helper.AppError)
	FindAll(params helper.PaginationParams, authorID, publisherID string) ([]Response, *helper.Meta, *helper.AppError)
	FindByID(id string) (*Response, *helper.AppError)
	Update(id string, req UpdateRequest) (*Response, *helper.AppError)
	Delete(id string) *helper.AppError

	// Cross-module lookup helpers (used by author/publisher services)
	FindBooksByAuthorID(authorID string) []author.BookResponse
	FindBooksByPublisherID(publisherID string) []publisher.BookResponse
}

type service struct {
	repo          Repository
	authorRepo    author.Repository
	publisherRepo publisher.Repository
}

func NewService(repo Repository, authorRepo author.Repository, publisherRepo publisher.Repository) Service {
	return &service{
		repo:          repo,
		authorRepo:    authorRepo,
		publisherRepo: publisherRepo,
	}
}

func (s *service) Create(req CreateRequest) (*Response, *helper.AppError) {
	// Validate author exists
	if _, err := s.authorRepo.FindByID(req.AuthorID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrBadRequest("author not found")
		}
		return nil, helper.ErrInternal("failed to validate author")
	}

	// Validate publisher exists
	if _, err := s.publisherRepo.FindByID(req.PublisherID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrBadRequest("publisher not found")
		}
		return nil, helper.ErrInternal("failed to validate publisher")
	}

	// Check ISBN uniqueness
	if existing, _ := s.repo.FindByISBN(req.ISBN); existing != nil {
		return nil, helper.ErrConflict("isbn already exists")
	}

	authorID, _ := uuid.Parse(req.AuthorID)
	publisherID, _ := uuid.Parse(req.PublisherID)

	b := &Book{
		Title:           req.Title,
		ISBN:            req.ISBN,
		Description:     req.Description,
		PublicationYear: req.PublicationYear,
		Pages:           req.Pages,
		AuthorID:        authorID,
		PublisherID:     publisherID,
	}

	if err := s.repo.Create(b); err != nil {
		return nil, helper.ErrInternal("failed to create book")
	}

	created, err := s.repo.FindByID(b.ID.String())
	if err != nil {
		return nil, helper.ErrInternal("failed to fetch created book")
	}

	return toResponse(created), nil
}

func (s *service) FindAll(params helper.PaginationParams, authorID, publisherID string) ([]Response, *helper.Meta, *helper.AppError) {
	books, meta, err := s.repo.FindAll(params, authorID, publisherID)
	if err != nil {
		return nil, nil, helper.ErrInternal("failed to fetch books")
	}

	responses := make([]Response, 0, len(books))
	for i := range books {
		responses = append(responses, *toResponse(&books[i]))
	}

	return responses, meta, nil
}

func (s *service) FindByID(id string) (*Response, *helper.AppError) {
	b, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("book")
		}
		return nil, helper.ErrInternal("failed to fetch book")
	}

	return toResponse(b), nil
}

func (s *service) Update(id string, req UpdateRequest) (*Response, *helper.AppError) {
	b, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("book")
		}
		return nil, helper.ErrInternal("failed to fetch book")
	}

	if req.AuthorID != nil {
		if _, err := s.authorRepo.FindByID(*req.AuthorID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, helper.ErrBadRequest("author not found")
			}
			return nil, helper.ErrInternal("failed to validate author")
		}
		aid, _ := uuid.Parse(*req.AuthorID)
		b.AuthorID = aid
	}

	if req.PublisherID != nil {
		if _, err := s.publisherRepo.FindByID(*req.PublisherID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, helper.ErrBadRequest("publisher not found")
			}
			return nil, helper.ErrInternal("failed to validate publisher")
		}
		pid, _ := uuid.Parse(*req.PublisherID)
		b.PublisherID = pid
	}

	if req.ISBN != nil && *req.ISBN != b.ISBN {
		if existing, _ := s.repo.FindByISBN(*req.ISBN); existing != nil && existing.ID != b.ID {
			return nil, helper.ErrConflict("isbn already exists")
		}
		b.ISBN = *req.ISBN
	}

	if req.Title != nil {
		b.Title = *req.Title
	}
	if req.Description != nil {
		b.Description = *req.Description
	}
	if req.PublicationYear != nil {
		b.PublicationYear = *req.PublicationYear
	}
	if req.Pages != nil {
		b.Pages = *req.Pages
	}

	if err := s.repo.Update(b); err != nil {
		return nil, helper.ErrInternal("failed to update book")
	}

	updated, _ := s.repo.FindByID(id)
	return toResponse(updated), nil
}

func (s *service) Delete(id string) *helper.AppError {
	if _, err := s.repo.FindByID(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.ErrNotFound("book")
		}
		return helper.ErrInternal("failed to fetch book")
	}

	if err := s.repo.Delete(id); err != nil {
		return helper.ErrInternal("failed to delete book")
	}

	return nil
}

// FindBooksByAuthorID provides book data for the author module's detail endpoint.
func (s *service) FindBooksByAuthorID(authorID string) []author.BookResponse {
	books, _ := s.repo.FindByAuthorID(authorID)
	result := make([]author.BookResponse, 0, len(books))
	for _, b := range books {
		result = append(result, author.BookResponse{
			ID:              b.ID.String(),
			Title:           b.Title,
			ISBN:            b.ISBN,
			PublicationYear: b.PublicationYear,
		})
	}
	return result
}

// FindBooksByPublisherID provides book data for the publisher module's detail endpoint.
func (s *service) FindBooksByPublisherID(publisherID string) []publisher.BookResponse {
	books, _ := s.repo.FindByPublisherID(publisherID)
	result := make([]publisher.BookResponse, 0, len(books))
	for _, b := range books {
		result = append(result, publisher.BookResponse{
			ID:              b.ID.String(),
			Title:           b.Title,
			ISBN:            b.ISBN,
			PublicationYear: b.PublicationYear,
		})
	}
	return result
}

func toResponse(b *Book) *Response {
	resp := &Response{
		ID:              b.ID.String(),
		Title:           b.Title,
		ISBN:            b.ISBN,
		Description:     b.Description,
		PublicationYear: b.PublicationYear,
		Pages:           b.Pages,
		AuthorID:        b.AuthorID.String(),
		PublisherID:     b.PublisherID.String(),
		CreatedAt:       b.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:       b.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if b.Author != nil {
		resp.Author = &AuthorResponse{ID: b.Author.ID.String(), Name: b.Author.Name}
	}
	if b.Publisher != nil {
		resp.Publisher = &PublisherResponse{ID: b.Publisher.ID.String(), Name: b.Publisher.Name}
	}
	return resp
}
