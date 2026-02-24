package book

import (
	"time"

	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID              uuid.UUID            `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title           string               `json:"title" gorm:"type:varchar(255);not null"`
	ISBN            string               `json:"isbn" gorm:"type:varchar(20);uniqueIndex;not null"`
	Description     string               `json:"description" gorm:"type:text"`
	PublicationYear int                  `json:"publication_year" gorm:"not null"`
	Pages           int                  `json:"pages"`
	AuthorID        uuid.UUID            `json:"author_id" gorm:"type:uuid;not null;index"`
	PublisherID     uuid.UUID            `json:"publisher_id" gorm:"type:uuid;not null;index"`
	Author          *author.Author       `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	Publisher       *publisher.Publisher `json:"publisher,omitempty" gorm:"foreignKey:PublisherID"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	DeletedAt       gorm.DeletedAt       `json:"deleted_at,omitempty" gorm:"index"`
}

func (b *Book) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}
