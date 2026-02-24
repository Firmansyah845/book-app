package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/Firmansyah845/book-app/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Error().
					Interface("panic", err).
					Str("method", c.Request.Method).
					Str("path", c.Request.URL.Path).
					Str("stack", string(debug.Stack())).
					Msg("panic recovered")

				c.AbortWithStatusJSON(http.StatusInternalServerError, handler.ErrorResponse{
					Message: "please contact admin",
					Code:    http.StatusInternalServerError,
				})
			}
		}()
		c.Next()
	}
}
