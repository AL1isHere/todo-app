package handler

import (
	"ms-auth/internal/middleware"
	"ms-auth/internal/model"
	"ms-auth/internal/service"
	"ms-auth/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	service           *service.AuthService
	superAdminSecret  string
	jwtSecret         string
}

func NewAuthHandler(service *service.AuthService, superAdminSecret, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		service:          service,
		superAdminSecret: superAdminSecret,
		jwtSecret:        jwtSecret,
	}
}

// Register handles POST /auth/register
// @Summary Register new user (Admin/Super Admin only)
// @Description Create a new user account. Admin can create customer/agent. Super Admin can create admin. Requires JWT token. Username is required (min 3 chars).
// @Tags Auth
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer JWT Token"
// @Param request body model.RegisterRequest true "Register request (email, username, password, name, role)"
// @Success 201 {object} map[string]interface{} "Successfully registered"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized - JWT required"
// @Failure 403 {object} map[string]string "Forbidden - insufficient permissions"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Check if it's a validation error
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			c.JSON(http.StatusBadRequest, utils.FormatValidationError(validationErrors))
			return
		}
		// For other errors (like JSON syntax errors)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	// Get authenticated user's role from JWT middleware context
	userRole, exists := c.Get("user_role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
			"message": "authentication required to create users",
		})
		return
	}

	role := userRole.(string)

	// Authorization logic based on role hierarchy
	switch role {
	case "admin":
		// Admin can only create customer and agent
		if req.Role != "customer" && req.Role != "agent" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
				"message": "admin can only create customer or agent accounts",
			})
			return
		}
	case "super_admin":
		// Super Admin can create admin (customer/agent/admin, but not super_admin via this endpoint)
		if req.Role == "super_admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
				"message": "super_admin role can only be created via /auth/super endpoint",
			})
			return
		}
		// Super admin can create customer, agent, admin
	default:
		// Customer and Agent cannot create accounts
		c.JSON(http.StatusForbidden, gin.H{
			"error": "forbidden",
			"message": "you do not have permission to create user accounts",
		})
		return
	}

	result, err := h.service.Register(&req)
	if err != nil {
		errMsg := err.Error()
		
		// Return appropriate status code based on error message
		if strings.Contains(errMsg, "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": errMsg})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully by " + role,
		"data": result,
	})
}

// Login handles POST /auth/login
// @Summary User login
// @Description Authenticate user with email or username and password, returns JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Login request (identifier can be email or username)"
// @Success 200 {object} map[string]interface{} "Successfully logged in"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Check if it's a validation error
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			c.JSON(http.StatusBadRequest, utils.FormatValidationError(validationErrors))
			return
		}
		// For other errors (like JSON syntax errors)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	result, err := h.service.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// RegisterSuperAdmin handles POST /auth/super
// @Summary Register new super admin user
// @Description Create a new super_admin user account (requires X-Super-Admin-Secret header). Username is required (min 3 chars).
// @Tags Auth
// @Accept json
// @Produce json
// @Param X-Super-Admin-Secret header string true "Super Admin Secret Token"
// @Param request body model.RegisterRequest true "Register request (email, username, password, name)"
// @Success 201 {object} map[string]interface{} "Successfully registered super admin"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized - invalid or missing secret"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/super [post]
func (h *AuthHandler) RegisterSuperAdmin(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Check if it's a validation error
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			c.JSON(http.StatusBadRequest, utils.FormatValidationError(validationErrors))
			return
		}
		// For other errors (like JSON syntax errors)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	result, err := h.service.RegisterSuperAdmin(&req)
	if err != nil {
		errMsg := err.Error()
		
		// Return appropriate status code based on error message
		if strings.Contains(errMsg, "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": errMsg})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "super admin registered successfully",
		"data":    result,
	})
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		// Public routes (no authentication required)
		auth.POST("/login", h.Login)
		
		// Protected routes (JWT authentication required)
		// Admin can create customer/agent, Super Admin can create admin
		auth.POST("/register", middleware.JWTAuth(h.jwtSecret), h.Register)
		
		// Super admin registration - protected by secret header
		auth.POST("/super", middleware.SuperAdminAuth(h.superAdminSecret), h.RegisterSuperAdmin)
	}
}
