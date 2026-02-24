package publisher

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

// BookLookupFn is a callback to fetch books by publisher from the book module.
type BookLookupFn func(publisherID string) []BookResponse

type service struct {
	repo    Repository
	booksFn BookLookupFn
}

func NewService(repo Repository, booksFn BookLookupFn) Service {
	return &service{repo: repo, booksFn: booksFn}
}

func (s *service) Create(req CreateRequest) (*Response, *helper.AppError) {
	p := &Publisher{Name: req.Name, Address: req.Address, Phone: req.Phone}

	if err := s.repo.Create(p); err != nil {
		return nil, helper.ErrInternal("failed to create publisher")
	}

	return toResponse(p, nil), nil
}

func (s *service) FindAll(params helper.PaginationParams) ([]Response, *helper.Meta, *helper.AppError) {
	publishers, meta, err := s.repo.FindAll(params)
	if err != nil {
		return nil, nil, helper.ErrInternal("failed to fetch publishers")
	}

	responses := make([]Response, 0, len(publishers))
	for i := range publishers {
		responses = append(responses, *toResponse(&publishers[i], nil))
	}

	return responses, meta, nil
}

func (s *service) FindByID(id string) (*Response, *helper.AppError) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("publisher")
		}
		return nil, helper.ErrInternal("failed to fetch publisher")
	}

	var books []BookResponse
	if s.booksFn != nil {
		books = s.booksFn(id)
	}

	return toResponse(p, books), nil
}

func (s *service) Update(id string, req UpdateRequest) (*Response, *helper.AppError) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrNotFound("publisher")
		}
		return nil, helper.ErrInternal("failed to fetch publisher")
	}

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Address != nil {
		p.Address = *req.Address
	}
	if req.Phone != nil {
		p.Phone = *req.Phone
	}

	if err := s.repo.Update(p); err != nil {
		return nil, helper.ErrInternal("failed to update publisher")
	}

	return toResponse(p, nil), nil
}

func (s *service) Delete(id string) *helper.AppError {
	if _, err := s.repo.FindByID(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.ErrNotFound("publisher")
		}
		return helper.ErrInternal("failed to fetch publisher")
	}

	if err := s.repo.Delete(id); err != nil {
		return helper.ErrInternal("failed to delete publisher")
	}

	return nil
}

func toResponse(p *Publisher, books []BookResponse) *Response {
	resp := &Response{
		ID:        p.ID.String(),
		Name:      p.Name,
		Address:   p.Address,
		Phone:     p.Phone,
		CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if len(books) > 0 {
		resp.Books = books
	}
	return resp
}
