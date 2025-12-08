package service

import (
	"errors"
	"fmt"
	"ms-user-management/internal/model"
	"ms-user-management/internal/repository"
)

type PermissionService struct {
	permRepo *repository.PermissionRepository
}

func NewPermissionService(permRepo *repository.PermissionRepository) *PermissionService {
	return &PermissionService{
		permRepo: permRepo,
	}
}

// CreatePermission creates a new permission (super_admin only)
func (s *PermissionService) CreatePermission(req *model.CreatePermissionRequest) (*model.Permission, error) {
	// Check if permission name already exists
	existing, _ := s.permRepo.GetByName(req.Name)
	if existing != nil {
		return nil, errors.New("permission name already exists")
	}

	// Check if resource+action combination already exists
	existingCombo, _ := s.permRepo.GetByResourceAndAction(req.Resource, req.Action)
	if existingCombo != nil {
		return nil, fmt.Errorf("permission for resource '%s' and action '%s' already exists", req.Resource, req.Action)
	}

	permission := &model.Permission{
		Name:        req.Name,
		Resource:    req.Resource,
		Action:      req.Action,
		Description: req.Description,
	}

	err := s.permRepo.Create(permission)
	if err != nil {
		return nil, err
	}

	return permission, nil
}

// GetAllPermissions retrieves all permissions with pagination
func (s *PermissionService) GetAllPermissions(page, limit int) ([]model.Permission, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	permissions, err := s.permRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.permRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return permissions, total, nil
}

// GetPermissionByID retrieves permission by ID
func (s *PermissionService) GetPermissionByID(id int) (*model.Permission, error) {
	permission, err := s.permRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("permission not found")
	}
	return permission, nil
}

// GetPermissionByName retrieves permission by name
func (s *PermissionService) GetPermissionByName(name string) (*model.Permission, error) {
	permission, err := s.permRepo.GetByName(name)
	if err != nil {
		return nil, errors.New("permission not found")
	}
	return permission, nil
}

// GetPermissionsByResource gets all permissions for a resource
func (s *PermissionService) GetPermissionsByResource(resource string) ([]model.Permission, error) {
	return s.permRepo.GetByResource(resource)
}

// UpdatePermission updates permission information
func (s *PermissionService) UpdatePermission(id int, req *model.UpdatePermissionRequest) (*model.Permission, error) {
	permission, err := s.permRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("permission not found")
	}

	// Update description if provided
	if req.Description != "" {
		permission.Description = req.Description
	}

	err = s.permRepo.Update(permission)
	if err != nil {
		return nil, err
	}

	return permission, nil
}

// DeletePermission deletes a permission
func (s *PermissionService) DeletePermission(id int) error {
	permission, err := s.permRepo.GetByID(id)
	if err != nil {
		return errors.New("permission not found")
	}

	// Check if permission is assigned to any roles
	roles, err := s.permRepo.GetRolesByPermissionID(permission.ID)
	if err != nil {
		return err
	}
	if len(roles) > 0 {
		return fmt.Errorf("cannot delete permission: assigned to %d role(s)", len(roles))
	}

	return s.permRepo.Delete(id)
}

// SearchPermissions searches permissions by query
func (s *PermissionService) SearchPermissions(query string, page, limit int) ([]model.Permission, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	permissions, err := s.permRepo.SearchPermissions(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	// For search, we approximate total count (can be improved)
	total := int64(len(permissions))
	if len(permissions) == limit {
		// There might be more results
		allCount, _ := s.permRepo.Count()
		total = allCount
	}

	return permissions, total, nil
}

// GetRolesByPermission gets all roles that have a specific permission
func (s *PermissionService) GetRolesByPermission(permissionID int) ([]model.Role, error) {
	// Check if permission exists
	_, err := s.permRepo.GetByID(permissionID)
	if err != nil {
		return nil, errors.New("permission not found")
	}

	return s.permRepo.GetRolesByPermissionID(permissionID)
}

// GetAvailableResources returns list of unique resources
func (s *PermissionService) GetAvailableResources() ([]string, error) {
	// This is a helper method to get all unique resources
	// Can be useful for UI dropdowns
	permissions, err := s.permRepo.GetAll(1000, 0) // Get all
	if err != nil {
		return nil, err
	}

	resourceMap := make(map[string]bool)
	for _, perm := range permissions {
		resourceMap[perm.Resource] = true
	}

	resources := make([]string, 0, len(resourceMap))
	for resource := range resourceMap {
		resources = append(resources, resource)
	}

	return resources, nil
}

// GetAvailableActions returns list of unique actions
func (s *PermissionService) GetAvailableActions() ([]string, error) {
	// This is a helper method to get all unique actions
	permissions, err := s.permRepo.GetAll(1000, 0) // Get all
	if err != nil {
		return nil, err
	}

	actionMap := make(map[string]bool)
	for _, perm := range permissions {
		actionMap[perm.Action] = true
	}

	actions := make([]string, 0, len(actionMap))
	for action := range actionMap {
		actions = append(actions, action)
	}

	return actions, nil
}
