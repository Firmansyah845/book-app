package handler

import (
	"net/http"

	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/internal/book"
	"github.com/Firmansyah845/book-app/internal/health_checks"
	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/Firmansyah845/book-app/internal/user"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	healthCheckService health_checks.Service
	userService        user.Service
	authorService      author.Service
	publisherService   publisher.Service
	bookService        book.Service
}

func NewHandler(db *gorm.DB) *Handler {
	// Repositories
	userRepo := user.NewRepository(db)
	authorRepo := author.NewRepository(db)
	publisherRepo := publisher.NewRepository(db)
	bookRepo := book.NewRepository(db)

	// Services
	healthCheckSvc := health_checks.NewService(db)
	userSvc := user.NewService(userRepo)
	bookSvc := book.NewService(bookRepo, authorRepo, publisherRepo)
	authorSvc := author.NewService(authorRepo, bookSvc.FindBooksByAuthorID)
	publisherSvc := publisher.NewService(publisherRepo, bookSvc.FindBooksByPublisherID)

	return &Handler{
		healthCheckService: *healthCheckSvc,
		userService:        userSvc,
		authorService:      authorSvc,
		publisherService:   publisherSvc,
		bookService:        bookSvc,
	}
}

type Response struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"contents"`
}

type ErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func asJsonResponse(c *gin.Context, httpStatus int, message string, data any) {
	c.JSON(httpStatus, Response{
		Message:    message,
		Data:       data,
		StatusCode: httpStatus,
	})
}

func asErrorResponse(c *gin.Context, httpStatus int, message string) {
	c.JSON(httpStatus, ErrorResponse{
		Message: message,
		Code:    httpStatus,
	})
}

func asInternalErrorResponse(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, gin.H{
		"message": err.Error(),
	})
}
