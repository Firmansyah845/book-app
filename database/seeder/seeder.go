package seeder

import (
	"log"

	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/internal/book"
	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/Firmansyah845/book-app/internal/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Run(db *gorm.DB) error {
	log.Println("🌱 Running database seeders...")

	if err := seedUsers(db); err != nil {
		return err
	}
	authorIDs, err := seedAuthors(db)
	if err != nil {
		return err
	}
	publisherIDs, err := seedPublishers(db)
	if err != nil {
		return err
	}
	if err := seedBooks(db, authorIDs, publisherIDs); err != nil {
		return err
	}

	log.Println("✅ Database seeding completed")
	return nil
}

func seedUsers(db *gorm.DB) error {
	var count int64
	db.Model(&user.User{}).Count(&count)
	if count > 0 {
		log.Println("  ⏭  Users already seeded")
		return nil
	}

	pw, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	users := []user.User{
		{ID: uuid.New(), Name: "Admin User", Email: "admin@bookstore.com", Password: string(pw)},
		{ID: uuid.New(), Name: "John Doe", Email: "john@bookstore.com", Password: string(pw)},
	}
	for _, u := range users {
		if err := db.Create(&u).Error; err != nil {
			return err
		}
	}
	log.Println("  ✅ Users seeded (password: password123)")
	return nil
}

func seedAuthors(db *gorm.DB) ([]uuid.UUID, error) {
	var count int64
	db.Model(&author.Author{}).Count(&count)
	if count > 0 {
		log.Println("  ⏭  Authors already seeded")
		var authors []author.Author
		db.Find(&authors)
		ids := make([]uuid.UUID, len(authors))
		for i, a := range authors {
			ids[i] = a.ID
		}
		return ids, nil
	}

	authors := []author.Author{
		{ID: uuid.New(), Name: "J.K. Rowling", Bio: "British author best known for Harry Potter.", BirthDate: "1965-07-31"},
		{ID: uuid.New(), Name: "George Orwell", Bio: "English novelist and essayist.", BirthDate: "1903-06-25"},
		{ID: uuid.New(), Name: "Haruki Murakami", Bio: "Japanese writer of surrealism and magical realism.", BirthDate: "1949-01-12"},
		{ID: uuid.New(), Name: "Tere Liye", Bio: "Indonesian novelist known for the Bumi series.", BirthDate: "1979-05-21"},
		{ID: uuid.New(), Name: "Andrea Hirata", Bio: "Indonesian author of the Laskar Pelangi tetralogy.", BirthDate: "1967-10-24"},
	}

	ids := make([]uuid.UUID, len(authors))
	for i, a := range authors {
		if err := db.Create(&a).Error; err != nil {
			return nil, err
		}
		ids[i] = a.ID
	}
	log.Println("  ✅ Authors seeded")
	return ids, nil
}

func seedPublishers(db *gorm.DB) ([]uuid.UUID, error) {
	var count int64
	db.Model(&publisher.Publisher{}).Count(&count)
	if count > 0 {
		log.Println("  ⏭  Publishers already seeded")
		var publishers []publisher.Publisher
		db.Find(&publishers)
		ids := make([]uuid.UUID, len(publishers))
		for i, p := range publishers {
			ids[i] = p.ID
		}
		return ids, nil
	}

	publishers := []publisher.Publisher{
		{ID: uuid.New(), Name: "Bloomsbury Publishing", Address: "50 Bedford Square, London", Phone: "+44-20-7631-5600"},
		{ID: uuid.New(), Name: "Secker & Warburg", Address: "20 Vauxhall Bridge Road, London", Phone: "+44-20-7840-8400"},
		{ID: uuid.New(), Name: "Gramedia Pustaka Utama", Address: "Jl. Palmerah Barat 29-37, Jakarta", Phone: "+62-21-5365-6000"},
		{ID: uuid.New(), Name: "Bentang Pustaka", Address: "Jl. Janti No.63, Yogyakarta", Phone: "+62-274-489-570"},
	}

	ids := make([]uuid.UUID, len(publishers))
	for i, p := range publishers {
		if err := db.Create(&p).Error; err != nil {
			return nil, err
		}
		ids[i] = p.ID
	}
	log.Println("  ✅ Publishers seeded")
	return ids, nil
}

func seedBooks(db *gorm.DB, authorIDs, publisherIDs []uuid.UUID) error {
	var count int64
	db.Model(&book.Book{}).Count(&count)
	if count > 0 {
		log.Println("  ⏭  Books already seeded")
		return nil
	}

	books := []book.Book{
		{ID: uuid.New(), Title: "Harry Potter and the Philosopher's Stone", ISBN: "9780747532699", Description: "First novel in the Harry Potter series.", PublicationYear: 1997, Pages: 223, AuthorID: authorIDs[0], PublisherID: publisherIDs[0]},
		{ID: uuid.New(), Title: "Harry Potter and the Chamber of Secrets", ISBN: "9780747538486", Description: "Second novel in the Harry Potter series.", PublicationYear: 1998, Pages: 251, AuthorID: authorIDs[0], PublisherID: publisherIDs[0]},
		{ID: uuid.New(), Title: "1984", ISBN: "9780451524935", Description: "A dystopian novel about totalitarianism.", PublicationYear: 1949, Pages: 328, AuthorID: authorIDs[1], PublisherID: publisherIDs[1]},
		{ID: uuid.New(), Title: "Animal Farm", ISBN: "9780451526342", Description: "An allegorical novella about the Russian Revolution.", PublicationYear: 1945, Pages: 112, AuthorID: authorIDs[1], PublisherID: publisherIDs[1]},
		{ID: uuid.New(), Title: "Norwegian Wood", ISBN: "9780375704024", Description: "A nostalgic story of loss.", PublicationYear: 1987, Pages: 296, AuthorID: authorIDs[2], PublisherID: publisherIDs[0]},
		{ID: uuid.New(), Title: "Bumi", ISBN: "9786020332956", Description: "Novel petualangan fantasi dari serial Bumi.", PublicationYear: 2014, Pages: 440, AuthorID: authorIDs[3], PublisherID: publisherIDs[2]},
		{ID: uuid.New(), Title: "Laskar Pelangi", ISBN: "9789793062792", Description: "Perjuangan anak-anak Belitung untuk pendidikan.", PublicationYear: 2005, Pages: 529, AuthorID: authorIDs[4], PublisherID: publisherIDs[3]},
		{ID: uuid.New(), Title: "Kafka on the Shore", ISBN: "9781400079278", Description: "A metaphysical novel with two interrelated plots.", PublicationYear: 2002, Pages: 467, AuthorID: authorIDs[2], PublisherID: publisherIDs[0]},
	}

	for _, b := range books {
		if err := db.Create(&b).Error; err != nil {
			return err
		}
	}
	log.Println("  ✅ Books seeded")
	return nil
}
