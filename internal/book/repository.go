package book

import (
	"github.com/Firmansyah845/book-app/pkg/helper"
	"gorm.io/gorm"
)

type Repository interface {
	Create(book *Book) error
	FindAll(params helper.PaginationParams, authorID, publisherID string) ([]Book, *helper.Meta, error)
	FindByID(id string) (*Book, error)
	FindByISBN(isbn string) (*Book, error)
	FindByAuthorID(authorID string) ([]Book, error)
	FindByPublisherID(publisherID string) ([]Book, error)
	Update(book *Book) error
	Delete(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

var sortFields = map[string]string{
	"title":            "title",
	"isbn":             "isbn",
	"publication_year": "publication_year",
	"pages":            "pages",
	"created_at":       "created_at",
	"updated_at":       "updated_at",
}

func (r *repository) Create(book *Book) error {
	return r.db.Create(book).Error
}

func (r *repository) FindAll(params helper.PaginationParams, authorID, publisherID string) ([]Book, *helper.Meta, error) {
	var books []Book

	query := r.db.Model(&Book{})

	if params.Search != "" {
		search := "%" + params.Search + "%"
		query = query.Where("title ILIKE ? OR isbn ILIKE ?", search, search)
	}
	if authorID != "" {
		query = query.Where("author_id = ?", authorID)
	}
	if publisherID != "" {
		query = query.Where("publisher_id = ?", publisherID)
	}

	meta, err := helper.Paginate(query, params, &books, sortFields)
	if err != nil {
		return nil, nil, err
	}

	// Preload relations after pagination
	if len(books) > 0 {
		ids := make([]string, len(books))
		for i, b := range books {
			ids[i] = b.ID.String()
		}
		if err := r.db.Preload("Author").Preload("Publisher").
			Where("id IN ?", ids).Find(&books).Error; err != nil {
			return nil, nil, err
		}
	}

	return books, meta, nil
}

func (r *repository) FindByID(id string) (*Book, error) {
	var b Book
	if err := r.db.Preload("Author").Preload("Publisher").
		Where("id = ?", id).First(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) FindByISBN(isbn string) (*Book, error) {
	var b Book
	if err := r.db.Where("isbn = ?", isbn).First(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repository) FindByAuthorID(authorID string) ([]Book, error) {
	var books []Book
	if err := r.db.Where("author_id = ?", authorID).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *repository) FindByPublisherID(publisherID string) ([]Book, error) {
	var books []Book
	if err := r.db.Where("publisher_id = ?", publisherID).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *repository) Update(book *Book) error {
	return r.db.Save(book).Error
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Book{}).Error
}
