package handler

import (
	"ms-user-management/internal/middleware"
	"ms-user-management/internal/model"
	"ms-user-management/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// CreateUser handles POST /internal/users (internal only)
// @Summary Create new user
// @Description Create a new user (internal service call)
// @Tags Internal
// @Accept json
// @Produce json
// @Security InternalToken
// @Param request body model.CreateUserRequest true "Create user request"
// @Success 201 {object} map[string]interface{} "User created successfully"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /internal/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.CreateUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": user})
}

// ValidateUser handles POST /internal/users/validate (internal only)
// @Summary Validate user credentials
// @Description Validate user email and password (internal service call)
// @Tags Internal
// @Accept json
// @Produce json
// @Security InternalToken
// @Param request body model.ValidateUserRequest true "Validate user request"
// @Success 200 {object} model.ValidateUserResponse "Validation result"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /internal/users/validate [post]
func (h *UserHandler) ValidateUser(c *gin.Context) {
	var req model.ValidateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.ValidateUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetAllUsers handles GET /users (JWT protected)
// @Summary Get all users
// @Description Get all users with pagination (requires JWT authentication)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} map[string]interface{} "Users data with pagination"
// @Failure 400 {object} map[string]string "Bad request"
// @Router /users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, total, err := h.service.GetAllUsers(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Authorization check: filter out super_admin users for non-super_admin users
	requesterRole, exists := c.Get("user_role")
	if !exists || requesterRole != model.RoleSuperAdmin {
		// Filter out super_admin users
		filteredUsers := make([]*model.User, 0)
		for _, user := range users {
			if user.Role != model.RoleSuperAdmin {
				filteredUsers = append(filteredUsers, user)
			}
		}
		users = filteredUsers
		// Adjust total count
		if total > 0 {
			total--
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": users,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetUser handles GET /users/:id (JWT protected)
// @Summary Get user by ID
// @Description Get user information by ID (requires JWT authentication)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} map[string]interface{} "User data"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "User not found"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.service.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Authorization check: prevent non-super_admin from viewing super_admin users
	if user.Role == model.RoleSuperAdmin {
		// Get requester role from context
		requesterRole, exists := c.Get("user_role")
		if !exists || requesterRole != model.RoleSuperAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions to view this user",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

// ChangeUserRole godoc
// @Summary Change user role
// @Description Change a user's role (super_admin only)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body model.ChangeUserRoleRequest true "New role ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id}/role [put]
func (h *UserHandler) ChangeUserRole(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req model.ChangeUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.ChangeUserRole(userID, req.RoleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user role updated successfully"})
}

// GetUserPermissions godoc
// @Summary Get user permissions
// @Description Get all permissions for a specific user (admin/super_admin only)
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id}/permissions [get]
func (h *UserHandler) GetUserPermissions(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	userWithPerms, err := h.service.GetUserWithPermissions(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"user":        userWithPerms,
			"permissions": userWithPerms.Permissions,
			"total":       len(userWithPerms.Permissions),
		},
	})
}

// GetMyPermissions godoc
// @Summary Get own permissions
// @Description Get all permissions for the authenticated user
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/me/permissions [get]
func (h *UserHandler) GetMyPermissions(c *gin.Context) {
	// Get user ID from JWT context
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userID, ok := userIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
		return
	}

	userWithPerms, err := h.service.GetUserWithPermissions(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"user":        userWithPerms,
			"permissions": userWithPerms.Permissions,
			"total":       len(userWithPerms.Permissions),
		},
	})
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete a user (admin/super_admin only)
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Get target user first to check authorization
	targetUser, err := h.service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Authorization check: only super_admin can delete admin or super_admin users
	requesterRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid token",
		})
		return
	}

	if targetUser.Role == model.RoleSuperAdmin || targetUser.Role == model.RoleAdmin {
		if requesterRole != model.RoleSuperAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions to delete this user",
			})
			return
		}
	}

	err = h.service.DeleteUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user deleted successfully",
	})
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user information (admin/super_admin only)
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body model.UpdateUserRequest true "Update user request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Get target user first to check authorization
	targetUser, err := h.service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Authorization check: prevent non-super_admin from updating super_admin or admin users
	requesterRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid token",
		})
		return
	}

	// Only super_admin can update super_admin or admin users
	if targetUser.Role == model.RoleSuperAdmin || targetUser.Role == model.RoleAdmin {
		if requesterRole != model.RoleSuperAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions to update this user",
			})
			return
		}
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.UpdateUser(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user updated successfully",
		"data":    user,
	})
}

// GetUserWithRole godoc
// @Summary Get user with role details
// @Description Get user information with full role details by ID
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id}/with-role [get]
func (h *UserHandler) GetUserWithRole(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	userWithRole, err := h.service.GetUserWithRole(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Authorization check: prevent non-super_admin from viewing super_admin users
	if userWithRole.Role.Name == model.RoleSuperAdmin {
		// Get requester role from context
		requesterRole, exists := c.Get("user_role")
		if !exists || requesterRole != model.RoleSuperAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions to view this user",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": userWithRole})
}

// GetMyProfile godoc
// @Summary Get own profile
// @Description Get authenticated user's profile information
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/me [get]
func (h *UserHandler) GetMyProfile(c *gin.Context) {
	// Get user ID from JWT context
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userID, ok := userIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
		return
	}

	// Get user with role details
	userWithRole, err := h.service.GetUserWithRole(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"id":        userWithRole.ID,
			"email":     userWithRole.Email,
			"username":  userWithRole.Username,
			"name":      userWithRole.Name,
			"last_name": userWithRole.LastName,
			"role": gin.H{
				"id":          userWithRole.Role.ID,
				"name":        userWithRole.Role.Name,
				"description": userWithRole.Role.Description,
				"level":       userWithRole.Role.Level,
			},
			"created_at": userWithRole.CreatedAt,
			"updated_at": userWithRole.UpdatedAt,
		},
	})
}

func (h *UserHandler) RegisterRoutes(r *gin.Engine, internalToken, jwtSecret string) {
	// Internal routes (protected by internal token)
	internal := r.Group("/internal")
	internal.Use(middleware.InternalAuth(internalToken))
	{
		internal.POST("/users", h.CreateUser)
		internal.POST("/users/validate", h.ValidateUser)
	}

	// Public routes (protected by JWT)
	users := r.Group("/users")
	users.Use(middleware.JWTAuth(jwtSecret))
	{
		users.GET("/:id", h.GetUser)
		users.GET("/:id/with-role", h.GetUserWithRole)     // Get user with role details
		users.PUT("/:id", h.UpdateUser)                 // Update user (admin/super_admin)
		users.GET("/:id/permissions", h.GetUserPermissions) // Get user permissions (admin/super_admin)
		users.GET("/me/permissions", h.GetMyPermissions)    // Get own permissions
		
		// Role management (super_admin only - will be protected by middleware in main.go)
		users.PUT("/:id/role", h.ChangeUserRole) // Change user role (super_admin)
	}
}
