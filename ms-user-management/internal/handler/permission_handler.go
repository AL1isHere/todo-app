package handler

import (
	"ms-user-management/internal/model"
	"ms-user-management/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermissionHandler struct {
	permService *service.PermissionService
}

func NewPermissionHandler(permService *service.PermissionService) *PermissionHandler {
	return &PermissionHandler{permService: permService}
}

// CreatePermission godoc
// @Summary Create new permission
// @Description Create a new permission (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreatePermissionRequest true "Permission details"
// @Success 201 {object} model.Permission
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /permissions [post]
func (h *PermissionHandler) CreatePermission(c *gin.Context) {
	var req model.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permission, err := h.permService.CreatePermission(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "permission created successfully",
		"data":    permission,
	})
}

// GetAllPermissions godoc
// @Summary Get all permissions
// @Description Get all permissions with pagination (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /permissions [get]
func (h *PermissionHandler) GetAllPermissions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	permissions, total, err := h.permService.GetAllPermissions(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": permissions,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetPermissionByID godoc
// @Summary Get permission by ID
// @Description Get permission details by ID (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param id path int true "Permission ID"
// @Success 200 {object} model.Permission
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /permissions/{id} [get]
func (h *PermissionHandler) GetPermissionByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid permission id"})
		return
	}

	permission, err := h.permService.GetPermissionByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": permission})
}

// GetPermissionsByResource godoc
// @Summary Get permissions by resource
// @Description Get all permissions for a specific resource (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param resource query string true "Resource name (e.g., users, roles, tickets)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /permissions/by-resource [get]
func (h *PermissionHandler) GetPermissionsByResource(c *gin.Context) {
	resource := c.Query("resource")
	if resource == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resource parameter is required"})
		return
	}

	permissions, err := h.permService.GetPermissionsByResource(resource)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     permissions,
		"resource": resource,
		"total":    len(permissions),
	})
}

// SearchPermissions godoc
// @Summary Search permissions
// @Description Search permissions by name, resource, or description (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /permissions/search [get]
func (h *PermissionHandler) SearchPermissions(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "search query is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	permissions, total, err := h.permService.SearchPermissions(query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  permissions,
		"query": query,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// UpdatePermission godoc
// @Summary Update permission
// @Description Update permission details (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Permission ID"
// @Param request body model.UpdatePermissionRequest true "Updated permission details"
// @Success 200 {object} model.Permission
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /permissions/{id} [put]
func (h *PermissionHandler) UpdatePermission(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid permission id"})
		return
	}

	var req model.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permission, err := h.permService.UpdatePermission(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "permission updated successfully",
		"data":    permission,
	})
}

// DeletePermission godoc
// @Summary Delete permission
// @Description Delete a permission (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param id path int true "Permission ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /permissions/{id} [delete]
func (h *PermissionHandler) DeletePermission(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid permission id"})
		return
	}

	err = h.permService.DeletePermission(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "permission deleted successfully"})
}

// GetRolesByPermission godoc
// @Summary Get roles by permission
// @Description Get all roles that have a specific permission (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Param id path int true "Permission ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /permissions/{id}/roles [get]
func (h *PermissionHandler) GetRolesByPermission(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid permission id"})
		return
	}

	roles, err := h.permService.GetRolesByPermission(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  roles,
		"total": len(roles),
	})
}

// GetAvailableResources godoc
// @Summary Get available resources
// @Description Get list of all unique resources (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /permissions/resources [get]
func (h *PermissionHandler) GetAvailableResources(c *gin.Context) {
	resources, err := h.permService.GetAvailableResources()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  resources,
		"total": len(resources),
	})
}

// GetAvailableActions godoc
// @Summary Get available actions
// @Description Get list of all unique actions (super_admin only)
// @Tags Permissions
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /permissions/actions [get]
func (h *PermissionHandler) GetAvailableActions(c *gin.Context) {
	actions, err := h.permService.GetAvailableActions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  actions,
		"total": len(actions),
	})
}

// RegisterRoutes registers all permission routes
func (h *PermissionHandler) RegisterRoutes(r *gin.RouterGroup) {
	permissions := r.Group("/permissions")
	{
		permissions.POST("", h.CreatePermission)                   // Create permission
		permissions.GET("", h.GetAllPermissions)                   // List all permissions
		permissions.GET("/search", h.SearchPermissions)            // Search permissions
		permissions.GET("/by-resource", h.GetPermissionsByResource) // Get by resource
		permissions.GET("/resources", h.GetAvailableResources)     // Get available resources
		permissions.GET("/actions", h.GetAvailableActions)         // Get available actions
		permissions.GET("/:id", h.GetPermissionByID)               // Get permission by ID
		permissions.PUT("/:id", h.UpdatePermission)                // Update permission
		permissions.DELETE("/:id", h.DeletePermission)             // Delete permission
		permissions.GET("/:id/roles", h.GetRolesByPermission)      // Get roles with permission
	}
}
