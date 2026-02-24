package middleware

import (
	"strings"

	"github.com/Firmansyah845/book-app/internal/config"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			helper.Unauthorized(c, "authorization header is required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			helper.Unauthorized(c, "authorization header format must be 'Bearer {token}'")
			c.Abort()
			return
		}

		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(config.JWT.Secret), nil
		})

		if err != nil || !token.Valid {
			helper.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			helper.Unauthorized(c, "invalid token claims")
			c.Abort()
			return
		}

		c.Set("user_id", claims["sub"])
		c.Set("user_email", claims["email"])
		c.Set("user_name", claims["name"])
		c.Next()
	}
}
