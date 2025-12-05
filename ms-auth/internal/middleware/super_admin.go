package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SuperAdminAuth validates the X-Super-Admin-Secret header
// This is used to protect the super admin registration endpoint
func SuperAdminAuth(expectedSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get secret from header
		secret := c.GetHeader("X-Super-Admin-Secret")

		if secret == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "header key required",
				"message": "the secret header are missing",
			})
			c.Abort()
			return
		}

		if secret != expectedSecret {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid magic key",
				"message": "the secret header are invalid",
			})
			c.Abort()
			return
		}

		// Secret is valid, continue
		c.Next()
	}
}
