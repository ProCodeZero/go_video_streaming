package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/procodezero/video-platform/pkg/auth"
)

func AuthMiddleware() gin.HandlerFunc {
	secret := os.Getenv("JWT_SECRET")
	return func(c *gin.Context) {
		tokenString, err := auth.GetBearerToken(c.Request.Header)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing authorization"})
			return
		}

		userID, role, err := auth.ValidateJWT(tokenString, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		c.Request.Header.Set("X-User-UUID", userID.String())
		c.Request.Header.Set("X-User-Role", role)

		if c.Request.Header.Get("X-Trace-ID") == "" {
			c.Request.Header.Set("X-Trace-ID", uuid.New().String())
		}
		c.Next()
	}
}
