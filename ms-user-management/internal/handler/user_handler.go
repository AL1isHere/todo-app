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
	service     *service.UserService
	authService *service.AuthorizationService
}

func NewUserHandler(service *service.UserService, authService *service.AuthorizationService) *UserHandler {
	return &UserHandler{
		service:     service,
		authService: authService,
	}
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

// CreateUserByAdmin handles POST /users (admin only)
// @Summary Create new user (Admin)
// @Description Create a new user with customer or agent role only (admin/super_admin)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.CreateUserRequest true "Create user request"
// @Success 201 {object} map[string]interface{} "User created successfully"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 403 {object} map[string]string "Forbidden - can only create customer or agent"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /users [post]
func (h *UserHandler) CreateUserByAdmin(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Admin can only create customer or agent users
	// Check by role name (backward compatibility)
	if req.Role != "" && req.Role != "customer" && req.Role != "agent" {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "admin can only create users with customer or agent role",
		})
		return
	}

	// Check by role_id (new RBAC system)
	// Role IDs: 1=customer, 2=agent, 3=admin, 4=super_admin
	if req.RoleID != 0 && req.RoleID != 1 && req.RoleID != 2 {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "admin can only create users with customer (role_id=1) or agent (role_id=2) role",
		})
		return
	}

	// If no role specified, default to customer
	if req.Role == "" && req.RoleID == 0 {
		req.Role = "customer"
		req.RoleID = 1
	}

	user, err := h.service.CreateUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created successfully",
		"data":    user,
	})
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
	// Get requester user ID
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user not authenticated",
		})
		return
	}

	requesterID, ok := userIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid user id in token",
		})
		return
	}

	// Check if user can list users
	canList, err := h.authService.CanListUsers(requesterID)
	if err != nil || !canList {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions to list users",
		})
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, total, err := h.service.GetAllUsers(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Filter users based on requester's role level
	filteredUsers, err := h.authService.FilterUsersForRequester(requesterID, users)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to filter users"})
		return
	}

	// Adjust total count based on filtered results
	filteredTotal := total - int64(len(users)-len(filteredUsers))

	c.JSON(http.StatusOK, gin.H{
		"data": filteredUsers,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": filteredTotal,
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
	// Get requester user ID
	requesterIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user not authenticated",
		})
		return
	}

	requesterID, ok := requesterIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid user id in token",
		})
		return
	}

	// Get target user ID
	idStr := c.Param("id")
	targetUserID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Check authorization
	canView, err := h.authService.CanViewUser(requesterID, targetUserID)
	if err != nil || !canView {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions to view this user",
		})
		return
	}

	// Get user data
	user, err := h.service.GetUserByID(targetUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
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
	// Get requester user ID
	requesterIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user not authenticated",
		})
		return
	}

	requesterID, ok := requesterIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid user id in token",
		})
		return
	}

	// Get target user ID
	targetUserID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Check authorization
	canDelete, err := h.authService.CanDeleteUser(requesterID, targetUserID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": err.Error(),
		})
		return
	}
	if !canDelete {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions to delete this user",
		})
		return
	}

	// Delete user
	err = h.service.DeleteUser(targetUserID)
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
	// Get requester user ID
	requesterIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user not authenticated",
		})
		return
	}

	requesterID, ok := requesterIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid user id in token",
		})
		return
	}

	// Get target user ID
	targetUserID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Check authorization
	canModify, err := h.authService.CanModifyUser(requesterID, targetUserID)
	if err != nil || !canModify {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions to update this user",
		})
		return
	}

	// Parse request
	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update user
	user, err := h.service.UpdateUser(targetUserID, &req)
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
	// Get requester user ID
	requesterIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user not authenticated",
		})
		return
	}

	requesterID, ok := requesterIDInterface.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "invalid user id in token",
		})
		return
	}

	// Get target user ID
	targetUserID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Check authorization
	canView, err := h.authService.CanViewUser(requesterID, targetUserID)
	if err != nil || !canView {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions to view this user",
		})
		return
	}

	// Get user with role data
	userWithRole, err := h.service.GetUserWithRole(targetUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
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
		users.GET("/:id/with-role", h.GetUserWithRole)      // Get user with role details
		users.PUT("/:id", h.UpdateUser)                     // Update user (admin/super_admin)
		users.GET("/:id/permissions", h.GetUserPermissions) // Get user permissions (admin/super_admin)
		users.GET("/me/permissions", h.GetMyPermissions)    // Get own permissions

		// Role management (super_admin only - will be protected by middleware in main.go)
		users.PUT("/:id/role", h.ChangeUserRole) // Change user role (super_admin)
	}
}
