package handler

import (
	"ms-auth/internal/middleware"
	"ms-auth/internal/model"
	"ms-auth/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service           *service.AuthService
	superAdminSecret  string
}

func NewAuthHandler(service *service.AuthService, superAdminSecret string) *AuthHandler {
	return &AuthHandler{
		service:          service,
		superAdminSecret: superAdminSecret,
	}
}

// Register handles POST /auth/register
// @Summary Register new user
// @Description Create a new user account with email and password. Allowed roles: customer, agent, admin. CANNOT create super_admin (use /auth/super instead)
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "Register request (role: customer/agent/admin only)"
// @Success 201 {object} map[string]interface{} "Successfully registered"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 403 {object} map[string]string "Forbidden - cannot create super_admin"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Register(&req)
	if err != nil {
		// Check if error is about super_admin restriction
		if err.Error() == "cannot create super_admin via public registration, use /auth/super endpoint" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
				"message": "super_admin role can only be created via /auth/super endpoint with X-Super-Admin-Secret header",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": result})
}

// Login handles POST /auth/login
// @Summary User login
// @Description Authenticate user with email and password, returns JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Login request"
// @Success 200 {object} map[string]interface{} "Successfully logged in"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
// @Description Create a new super_admin user account (requires X-Super-Admin-Secret header)
// @Tags Auth
// @Accept json
// @Produce json
// @Param X-Super-Admin-Secret header string true "Super Admin Secret Token"
// @Param request body model.RegisterRequest true "Register request"
// @Success 201 {object} map[string]interface{} "Successfully registered super admin"
// @Failure 400 {object} map[string]string "Bad request"
// @Failure 401 {object} map[string]string "Unauthorized - invalid or missing secret"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/super [post]
func (h *AuthHandler) RegisterSuperAdmin(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.RegisterSuperAdmin(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		
		// Super admin registration - protected by secret header
		auth.POST("/super", middleware.SuperAdminAuth(h.superAdminSecret), h.RegisterSuperAdmin)
	}
}
