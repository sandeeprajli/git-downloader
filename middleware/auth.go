package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// APIKeyAuth returns a Gin middleware that validates requests
// using an API key passed in the "X-API-Key" header.
//
// The expected key is read from the API_KEY environment variable.
// If API_KEY is not set, all requests are allowed (open access).
//
// Usage in main.go:
//
//	authorized := r.Group("/api/v1")
//	authorized.Use(middleware.APIKeyAuth())
func APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		expectedKey := os.Getenv("API_KEY")

		// If no API_KEY is configured, skip auth (open access)
		if expectedKey == "" {
			c.Next()
			return
		}

		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing X-API-Key header",
			})
			return
		}

		if apiKey != expectedKey {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "invalid API key",
			})
			return
		}

		c.Next()
	}
}
