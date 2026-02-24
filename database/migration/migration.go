package migration

import (
	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/internal/book"
	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/Firmansyah845/book-app/internal/user"
	"gorm.io/gorm"
)

func Run(db *gorm.DB) error {
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "pgcrypto"`)

	err := db.AutoMigrate(
		&user.User{},
		&author.Author{},
		&publisher.Publisher{},
		&book.Book{},
	)
	if err != nil {
		return err
	}

	return nil
}
