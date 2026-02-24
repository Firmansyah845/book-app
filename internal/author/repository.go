package author

import (
	"github.com/Firmansyah845/book-app/pkg/helper"
	"gorm.io/gorm"
)

type Repository interface {
	Create(author *Author) error
	FindAll(params helper.PaginationParams) ([]Author, *helper.Meta, error)
	FindByID(id string) (*Author, error)
	Update(author *Author) error
	Delete(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

var sortFields = map[string]string{
	"name":       "name",
	"created_at": "created_at",
	"updated_at": "updated_at",
}

func (r *repository) Create(author *Author) error {
	return r.db.Create(author).Error
}

func (r *repository) FindAll(params helper.PaginationParams) ([]Author, *helper.Meta, error) {
	var authors []Author

	query := r.db.Model(&Author{})
	if params.Search != "" {
		query = query.Where("name ILIKE ?", "%"+params.Search+"%")
	}

	meta, err := helper.Paginate(query, params, &authors, sortFields)
	if err != nil {
		return nil, nil, err
	}

	return authors, meta, nil
}

func (r *repository) FindByID(id string) (*Author, error) {
	var a Author
	if err := r.db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repository) Update(author *Author) error {
	return r.db.Save(author).Error
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Author{}).Error
}
