package author

import (
	"github.com/Firmansyah845/book-app/pkg/helper"
	"gorm.io/gorm"
)

type Service interface {
	Create(req CreateRequest) (*Response, *helper.AppError)
	FindAll(params helper.PaginationParams) ([]Response, *helper.Meta, *helper.AppError)
	FindByID(id string) (*Response, *helper.AppError)
	Update(id string, req UpdateRequest) (*Response, *helper.AppError)
	Delete(id string) *helper.AppError
}

// BookLookupFn is a callback to fetch books by author from the book module.
// This avoids circular dependency between author and book packages.
type BookLookupFn func(authorID string) []BookResponse

type service struct {
	repo    Repository
	booksFn BookLookupFn
}

func NewService(repo Repository, booksFn BookLookupFn) Service {
	return &service{repo: repo, booksFn: booksFn}
}

func (s *service) Create(req CreateRequest) (*Response, *helper.AppError) {
	a := &Author{Name: req.Name, Bio: req.Bio, BirthDate: req.BirthDate}

	if err := s.repo.Create(a); err != nil {
		return nil, helper.ErrInternal("failed to create author")
	}

	return toResponse(a, nil), nil
}

func (s *service) FindAll(params helper.PaginationParams) ([]Response, *helper.Meta, *helper.AppError) {
	authors, meta, err := s.repo.FindAll(params)
	if err != nil {
		return nil, nil, helper.ErrInternal("failed to fetch authors")
	}

	responses := make([]Response, 0, len(authors))
	for i := range authors {
		responses = append(responses, *toResponse(&authors[i], nil))
	}

	return responses, meta, nil
}

func (s *service) FindByID(id string) (*Response, *helper.AppError) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("author")
		}
		return nil, helper.ErrInternal("failed to fetch author")
	}

	var books []BookResponse
	if s.booksFn != nil {
		books = s.booksFn(id)
	}

	return toResponse(a, books), nil
}

func (s *service) Update(id string, req UpdateRequest) (*Response, *helper.AppError) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("author")
		}
		return nil, helper.ErrInternal("failed to fetch author")
	}

	if req.Name != nil {
		a.Name = *req.Name
	}
	if req.Bio != nil {
		a.Bio = *req.Bio
	}
	if req.BirthDate != nil {
		a.BirthDate = *req.BirthDate
	}

	if err := s.repo.Update(a); err != nil {
		return nil, helper.ErrInternal("failed to update author")
	}

	return toResponse(a, nil), nil
}

func (s *service) Delete(id string) *helper.AppError {
	if _, err := s.repo.FindByID(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.ErrNotFound("author")
		}
		return helper.ErrInternal("failed to fetch author")
	}

	if err := s.repo.Delete(id); err != nil {
		return helper.ErrInternal("failed to delete author")
	}

	return nil
}

func toResponse(a *Author, books []BookResponse) *Response {
	resp := &Response{
		ID:        a.ID.String(),
		Name:      a.Name,
		Bio:       a.Bio,
		BirthDate: a.BirthDate,
		CreatedAt: a.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: a.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if len(books) > 0 {
		resp.Books = books
	}
	return resp
}
