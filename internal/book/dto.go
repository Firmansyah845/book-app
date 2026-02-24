package book

type CreateRequest struct {
	Title           string `json:"title" binding:"required,min=1,max=255"`
	ISBN            string `json:"isbn" binding:"required,min=10,max=20"`
	Description     string `json:"description" binding:"max=5000"`
	PublicationYear int    `json:"publication_year" binding:"required,gte=1000,lte=2100"`
	Pages           int    `json:"pages" binding:"omitempty,gte=1"`
	AuthorID        string `json:"author_id" binding:"required,uuid"`
	PublisherID     string `json:"publisher_id" binding:"required,uuid"`
}

type UpdateRequest struct {
	Title           *string `json:"title" binding:"omitempty,min=1,max=255"`
	ISBN            *string `json:"isbn" binding:"omitempty,min=10,max=20"`
	Description     *string `json:"description" binding:"omitempty,max=5000"`
	PublicationYear *int    `json:"publication_year" binding:"omitempty,gte=1000,lte=2100"`
	Pages           *int    `json:"pages" binding:"omitempty,gte=1"`
	AuthorID        *string `json:"author_id" binding:"omitempty,uuid"`
	PublisherID     *string `json:"publisher_id" binding:"omitempty,uuid"`
}

type Response struct {
	ID              string             `json:"id"`
	Title           string             `json:"title"`
	ISBN            string             `json:"isbn"`
	Description     string             `json:"description"`
	PublicationYear int                `json:"publication_year"`
	Pages           int                `json:"pages"`
	AuthorID        string             `json:"author_id"`
	PublisherID     string             `json:"publisher_id"`
	Author          *AuthorResponse    `json:"author,omitempty"`
	Publisher       *PublisherResponse `json:"publisher,omitempty"`
	CreatedAt       string             `json:"created_at"`
	UpdatedAt       string             `json:"updated_at"`
}

type AuthorResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PublisherResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
