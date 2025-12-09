package service

import (
	"errors"
	"fmt"
	"ms-user-management/internal/model"
	"ms-user-management/internal/repository"
)

type RoleService struct {
	roleRepo *repository.RoleRepository
	permRepo *repository.PermissionRepository
	userRepo *repository.UserRepository
}

func NewRoleService(roleRepo *repository.RoleRepository, permRepo *repository.PermissionRepository, userRepo *repository.UserRepository) *RoleService {
	return &RoleService{
		roleRepo: roleRepo,
		permRepo: permRepo,
		userRepo: userRepo,
	}
}

// CreateRole creates a new role (super_admin only)
func (s *RoleService) CreateRole(req *model.CreateRoleRequest) (*model.Role, error) {
	// Check if role name already exists
	existing, _ := s.roleRepo.GetByName(req.Name)
	if existing != nil {
		return nil, errors.New("role name already exists")
	}

	// Validate role name is not a system role name
	if model.IsSystemRole(req.Name) {
		return nil, errors.New("cannot create role with system role name")
	}

	// Validate level range
	if req.Level < 1 || req.Level > 10 {
		return nil, errors.New("role level must be between 1 and 10")
	}

	role := &model.Role{
		Name:         req.Name,
		Description:  req.Description,
		Level:        req.Level,
		IsSystemRole: false, // Custom roles are never system roles
	}

	err := s.roleRepo.Create(role)
	if err != nil {
		return nil, err
	}

	return role, nil
}

// GetAllRoles retrieves all roles with pagination
func (s *RoleService) GetAllRoles(page, limit int) ([]model.Role, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	roles, err := s.roleRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.roleRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

// GetRoleByID retrieves role by ID
func (s *RoleService) GetRoleByID(id int) (*model.Role, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("role not found")
	}
	return role, nil
}

// GetRoleByName retrieves role by name
func (s *RoleService) GetRoleByName(name string) (*model.Role, error) {
	role, err := s.roleRepo.GetByName(name)
	if err != nil {
		return nil, errors.New("role not found")
	}
	return role, nil
}

// GetRoleWithPermissions retrieves role with its permissions
func (s *RoleService) GetRoleWithPermissions(id int) (*model.RoleWithPermissions, error) {
	roleWithPerms, err := s.roleRepo.GetRoleWithPermissions(id)
	if err != nil {
		return nil, errors.New("role not found")
	}
	return roleWithPerms, nil
}

// UpdateRole updates role information
func (s *RoleService) UpdateRole(id int, req *model.UpdateRoleRequest) (*model.Role, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("role not found")
	}

	// Prevent updating system roles
	if role.IsSystemRole {
		return nil, errors.New("cannot update system role")
	}

	// Update fields if provided
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.Level > 0 {
		if req.Level < 1 || req.Level > 10 {
			return nil, errors.New("role level must be between 1 and 10")
		}
		role.Level = req.Level
	}

	err = s.roleRepo.Update(role)
	if err != nil {
		return nil, err
	}

	return role, nil
}

// DeleteRole deletes a role
func (s *RoleService) DeleteRole(id int) error {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return errors.New("role not found")
	}

	// Prevent deleting system roles
	if role.IsSystemRole {
		return errors.New("cannot delete system role")
	}

	// Check if role is assigned to any users
	userCount, err := s.userRepo.CountUsersByRoleID(id)
	if err != nil {
		return err
	}
	
	if userCount > 0 {
		return fmt.Errorf("cannot delete role: %d users are currently assigned to this role", userCount)
	}

	return s.roleRepo.Delete(id)
}

// AssignPermissionsToRole assigns permissions to a role
func (s *RoleService) AssignPermissionsToRole(roleID int, permissionIDs []int) error {
	// Check if role exists
	role, err := s.roleRepo.GetByID(roleID)
	if err != nil {
		return errors.New("role not found")
	}

	// Prevent modifying system role permissions (optional - can be removed if needed)
	if role.IsSystemRole {
		return errors.New("cannot modify system role permissions")
	}

	// Validate all permission IDs exist
	permissions, err := s.permRepo.GetPermissionsByIDs(permissionIDs)
	if err != nil {
		return err
	}
	if len(permissions) != len(permissionIDs) {
		return errors.New("one or more permission IDs are invalid")
	}

	// Assign permissions
	return s.roleRepo.AssignPermissions(roleID, permissionIDs)
}

// RemovePermissionsFromRole removes specific permissions from a role
func (s *RoleService) RemovePermissionsFromRole(roleID int, permissionIDs []int) error {
	// Check if role exists
	role, err := s.roleRepo.GetByID(roleID)
	if err != nil {
		return errors.New("role not found")
	}

	// Prevent modifying system role permissions
	if role.IsSystemRole {
		return errors.New("cannot modify system role permissions")
	}

	return s.roleRepo.RemovePermissions(roleID, permissionIDs)
}

// GetRolePermissions gets all permissions for a role
func (s *RoleService) GetRolePermissions(roleID int) ([]model.Permission, error) {
	// Check if role exists
	_, err := s.roleRepo.GetByID(roleID)
	if err != nil {
		return nil, errors.New("role not found")
	}

	return s.roleRepo.GetPermissionsByRoleID(roleID)
}

// CheckRoleHasPermission checks if a role has a specific permission
func (s *RoleService) CheckRoleHasPermission(roleID int, permissionName string) (bool, error) {
	return s.roleRepo.CheckRoleHasPermission(roleID, permissionName)
}
