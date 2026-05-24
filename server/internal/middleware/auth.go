package middleware

import (
	"net/http"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "userID"
	ContextUsernameKey = "username"
)

func AuthMiddleware(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// get header from Authorization header
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"errmsg": "missing Authorization header",
			})
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))

		// validate token and get claims
		claims, err := authService.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"errmsg": "invalid token: " + err.Error(),
			})
			return
		}

		c.Set(ContextUserIDKey, claims.Subject)
		c.Set(ContextUsernameKey, claims.Username)
		c.Next()
	}
}
