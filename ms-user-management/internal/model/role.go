package model

import "time"

// Role represents a user role in the RBAC system
type Role struct {
	ID           int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:name;uniqueIndex;not null" json:"name"`
	Description  string    `gorm:"column:description" json:"description"`
	Level        int       `gorm:"column:level;not null" json:"level"`
	IsSystemRole bool      `gorm:"column:is_system_role;default:false" json:"is_system_role"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Role) TableName() string {
	return "roles"
}

// RoleWithPermissions includes role with its permissions
type RoleWithPermissions struct {
	Role
	Permissions []Permission `json:"permissions"`
}

// CreateRoleRequest for creating new role
type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=50,alphanum"`
	Description string `json:"description" binding:"max=255"`
	Level       int    `json:"level" binding:"required,min=1,max=10"`
}

// UpdateRoleRequest for updating role
type UpdateRoleRequest struct {
	Description string `json:"description" binding:"max=255"`
	Level       int    `json:"level" binding:"min=1,max=10"`
}

// AssignPermissionsRequest for assigning permissions to role
type AssignPermissionsRequest struct {
	PermissionIDs []int `json:"permission_ids" binding:"required,min=1"`
}

// ChangeUserRoleRequest for changing user's role
type ChangeUserRoleRequest struct {
	RoleID int `json:"role_id" binding:"required,min=1"`
}

// RoleConstants for system roles
const (
	RoleCustomer   = "customer"
	RoleAgent      = "agent"
	RoleAdmin      = "admin"
	RoleSuperAdmin = "super_admin"
)

// IsSystemRole checks if role name is a system role
func IsSystemRole(roleName string) bool {
	systemRoles := []string{RoleCustomer, RoleAgent, RoleAdmin, RoleSuperAdmin}
	for _, sr := range systemRoles {
		if sr == roleName {
			return true
		}
	}
	return false
}
