package app

import (
	"time"

	"github.com/Firmansyah845/book-app/internal/database"
	"github.com/Firmansyah845/book-app/internal/handler"
	"github.com/Firmansyah845/book-app/pkg/middleware"

	"github.com/gin-gonic/gin"
)

var rateLimiterStore = middleware.NewRateLimiterStore(
	60,            // 60 requests per minute
	10,            // burst up to 10
	5*time.Minute, // cleanup visitors inactive for 5 minutes
)

func newRouter() *gin.Engine {
	routerGinNew := gin.New()
	routerGinNew.Use(gin.Logger())
	routerGinNew.Use(middleware.RequestID())
	routerGinNew.Use(middleware.Recover())
	routerGinNew.Use(rateLimiterStore.Middleware())

	return routerGinNew
}

func router() *gin.Engine {
	routerInit := newRouter()

	routerInit.GET("/ping", handler.Ping)

	dbConnection := database.DBConnection
	postgreDB := dbConnection[database.PostgresDb]
	handlerR := handler.NewHandler(postgreDB)

	routerInit.GET("/health-check", handlerR.HealthCheck)

	// Auth (public)
	auth := routerInit.Group("/api/v1/auth")
	{
		auth.POST("/register", handlerR.Register)
		auth.POST("/login", handlerR.Login)
	}

	// Protected routes
	v1 := routerInit.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware())
	{
		v1.GET("/auth/me", handlerR.Me)

		// Authors
		v1.POST("/authors", handlerR.CreateAuthor)
		v1.GET("/authors", handlerR.GetAuthors)
		v1.GET("/authors/:id", handlerR.GetAuthor)
		v1.PUT("/authors/:id", handlerR.UpdateAuthor)
		v1.DELETE("/authors/:id", handlerR.DeleteAuthor)

		// Publishers
		v1.POST("/publishers", handlerR.CreatePublisher)
		v1.GET("/publishers", handlerR.GetPublishers)
		v1.GET("/publishers/:id", handlerR.GetPublisher)
		v1.PUT("/publishers/:id", handlerR.UpdatePublisher)
		v1.DELETE("/publishers/:id", handlerR.DeletePublisher)

		// Books
		v1.POST("/books", handlerR.CreateBook)
		v1.GET("/books", handlerR.GetBooks)
		v1.GET("/books/:id", handlerR.GetBook)
		v1.PUT("/books/:id", handlerR.UpdateBook)
		v1.DELETE("/books/:id", handlerR.DeleteBook)
	}
	return routerInit
}
