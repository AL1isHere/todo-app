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

	c.JSON(http.StatusOK, gin.H{"data": user})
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
	}
}
