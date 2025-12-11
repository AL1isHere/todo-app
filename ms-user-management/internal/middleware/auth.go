package middleware

import (
	"ms-user-management/internal/repository"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// InternalAuth middleware for internal service-to-service calls
func InternalAuth(internalToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-Internal-Token")
		if token == "" || token != internalToken {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid or missing internal token",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// JWTAuth middleware for JWT token validation
func JWTAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "authorization header required",
			})
			c.Abort()
			return
		}

		// Extract token
		var tokenString string
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString = parts[1]
		} else {
			tokenString = authHeader
		}

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid token",
			})
			c.Abort()
			return
		}

		// Extract claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Convert user_id from float64 to int
			if userID, ok := claims["user_id"].(float64); ok {
				c.Set("user_id", int(userID))
			}
			c.Set("user_email", claims["email"])
			if role, ok := claims["role"].(string); ok {
				c.Set("user_role", role)
			}
		}

		c.Next()
	}
}

// JWTAuthWithRole middleware for JWT token validation with role extraction
// This version loads user role information for RBAC
func JWTAuthWithRole(jwtSecret string, userRepo *repository.UserRepository, roleRepo *repository.RoleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "authorization header required",
			})
			c.Abort()
			return
		}

		// Extract token
		var tokenString string
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString = parts[1]
		} else {
			tokenString = authHeader
		}

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid token",
			})
			c.Abort()
			return
		}

		// Extract claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Set basic user info
			c.Set("user_email", claims["email"])
			
			// Get user ID and convert to int
			var userID int
			switch v := claims["user_id"].(type) {
			case float64:
				userID = int(v)
			case int:
				userID = v
			default:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "unauthorized",
					"message": "invalid token",
				})
				c.Abort()
				return
			}
			c.Set("user_id", userID)

			// Load user to get role information
			user, err := userRepo.FindByID(userID)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "unauthorized",
					"message": "invalid token",
				})
				c.Abort()
				return
			}

			// Set role information in context
			c.Set("user_role", user.Role)      // Role name (string) for backward compatibility
			c.Set("user_role_id", user.RoleID) // Role ID (int) for RBAC

			// Load role details to get role level
			role, err := roleRepo.GetByID(user.RoleID)
			if err == nil {
				c.Set("user_role_level", role.Level) // Role level (int) for level-based authorization
			}

			// Optionally load and cache permissions (for performance)
			// Uncomment if you want to cache permissions in context
			/*
			permissions, err := roleRepo.GetPermissionsByRoleID(user.RoleID)
			if err == nil {
				c.Set("user_permissions", permissions)
			}
			*/
		}

		c.Next()
	}
}
