package author

type CreateRequest struct {
	Name      string `json:"name" binding:"required,min=2,max=255"`
	Bio       string `json:"bio" binding:"max=5000"`
	BirthDate string `json:"birth_date" binding:"omitempty"`
}

type UpdateRequest struct {
	Name      *string `json:"name" binding:"omitempty,min=2,max=255"`
	Bio       *string `json:"bio" binding:"omitempty,max=5000"`
	BirthDate *string `json:"birth_date" binding:"omitempty"`
}

type Response struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Bio       string         `json:"bio"`
	BirthDate string         `json:"birth_date"`
	Books     []BookResponse `json:"books,omitempty"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// BookResponse is a lightweight book representation used inside author detail.
type BookResponse struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	ISBN            string `json:"isbn"`
	PublicationYear int    `json:"publication_year"`
}
