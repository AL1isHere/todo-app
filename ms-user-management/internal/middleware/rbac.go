package middleware

import (
	"ms-user-management/internal/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RBACMiddleware holds the role repository for permission checking
type RBACMiddleware struct {
	roleRepo *repository.RoleRepository
}

// NewRBACMiddleware creates a new RBAC middleware instance
func NewRBACMiddleware(roleRepo *repository.RoleRepository) *RBACMiddleware {
	return &RBACMiddleware{roleRepo: roleRepo}
}

// RequireSuperAdmin middleware - only level 10 (super_admin) can access
func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user role level from context (set by JWTAuth middleware)
		roleLevelInterface, exists := c.Get("user_role_level")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role level not found in context",
			})
			c.Abort()
			return
		}

		roleLevel, ok := roleLevelInterface.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role level format",
			})
			c.Abort()
			return
		}

		// Only level 10 (super_admin level) can access
		if roleLevel < 10 {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "super admin role required (level 10)",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin middleware - level 5+ (admin and super_admin) can access
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user role level from context (set by JWTAuth middleware)
		roleLevelInterface, exists := c.Get("user_role_level")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role level not found in context",
			})
			c.Abort()
			return
		}

		roleLevel, ok := roleLevelInterface.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role level format",
			})
			c.Abort()
			return
		}

		// Only level 5+ (admin level or higher) can access
		if roleLevel < 5 {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "admin role required (level 5+)",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAgent middleware - agent, admin, and super_admin can access
func RequireAgent() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleInterface, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role not found in context",
			})
			c.Abort()
			return
		}

		role, ok := roleInterface.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role format",
			})
			c.Abort()
			return
		}

		if role != "agent" && role != "admin" && role != "super_admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "agent role or higher required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole middleware - check if user has one of the specified roles
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleInterface, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role not found in context",
			})
			c.Abort()
			return
		}

		userRole, ok := roleInterface.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role format",
			})
			c.Abort()
			return
		}

		// Check if user role is in allowed roles
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions",
		})
		c.Abort()
	}
}

// RequirePermission middleware - check if user has a specific permission
func (m *RBACMiddleware) RequirePermission(permissionName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user role ID from context
		roleIDInterface, exists := c.Get("user_role_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role ID not found in context",
			})
			c.Abort()
			return
		}

		roleID, ok := roleIDInterface.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role ID format",
			})
			c.Abort()
			return
		}

		// Check if role has the required permission
		hasPermission, err := m.roleRepo.CheckRoleHasPermission(roleID, permissionName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal server error",
				"message": "failed to check permission",
			})
			c.Abort()
			return
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "permission '" + permissionName + "' required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission middleware - check if user has at least one of the specified permissions
func (m *RBACMiddleware) RequireAnyPermission(permissionNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleIDInterface, exists := c.Get("user_role_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role ID not found in context",
			})
			c.Abort()
			return
		}

		roleID, ok := roleIDInterface.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role ID format",
			})
			c.Abort()
			return
		}

		// Check if role has any of the required permissions
		for _, permName := range permissionNames {
			hasPermission, err := m.roleRepo.CheckRoleHasPermission(roleID, permName)
			if err != nil {
				continue // Skip on error, check next permission
			}
			if hasPermission {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "at least one of the required permissions is needed",
		})
		c.Abort()
	}
}

// RequireAllPermissions middleware - check if user has all specified permissions
func (m *RBACMiddleware) RequireAllPermissions(permissionNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleIDInterface, exists := c.Get("user_role_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user role ID not found in context",
			})
			c.Abort()
			return
		}

		roleID, ok := roleIDInterface.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid user role ID format",
			})
			c.Abort()
			return
		}

		// Check if role has all required permissions
		for _, permName := range permissionNames {
			hasPermission, err := m.roleRepo.CheckRoleHasPermission(roleID, permName)
			if err != nil || !hasPermission {
				c.JSON(http.StatusForbidden, gin.H{
					"error":   "forbidden",
					"message": "permission '" + permName + "' required",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// RequireResourcePermission middleware - check permission for a specific resource and action
// Example: RequireResourcePermission("users", "update")
func (m *RBACMiddleware) RequireResourcePermission(resource, action string) gin.HandlerFunc {
	permissionName := resource + "." + action
	return m.RequirePermission(permissionName)
}
