package publisher

import (
	"github.com/Firmansyah845/book-app/pkg/helper"
	"gorm.io/gorm"
)

type Repository interface {
	Create(publisher *Publisher) error
	FindAll(params helper.PaginationParams) ([]Publisher, *helper.Meta, error)
	FindByID(id string) (*Publisher, error)
	Update(publisher *Publisher) error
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

func (r *repository) Create(publisher *Publisher) error {
	return r.db.Create(publisher).Error
}

func (r *repository) FindAll(params helper.PaginationParams) ([]Publisher, *helper.Meta, error) {
	var publishers []Publisher

	query := r.db.Model(&Publisher{})
	if params.Search != "" {
		query = query.Where("name ILIKE ?", "%"+params.Search+"%")
	}

	meta, err := helper.Paginate(query, params, &publishers, sortFields)
	if err != nil {
		return nil, nil, err
	}

	return publishers, meta, nil
}

func (r *repository) FindByID(id string) (*Publisher, error) {
	var p Publisher
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) Update(publisher *Publisher) error {
	return r.db.Save(publisher).Error
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Publisher{}).Error
}
