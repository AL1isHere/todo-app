package model

import "time"

// Permission represents a system permission
type Permission struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"column:name;uniqueIndex;not null" json:"name"`
	Resource    string    `gorm:"column:resource;not null" json:"resource"`
	Action      string    `gorm:"column:action;not null" json:"action"`
	Description string    `gorm:"column:description" json:"description"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Permission) TableName() string {
	return "permissions"
}

// RolePermission represents the junction table between roles and permissions
type RolePermission struct {
	RoleID       int       `gorm:"column:role_id;primaryKey" json:"role_id"`
	PermissionID int       `gorm:"column:permission_id;primaryKey" json:"permission_id"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}

// CreatePermissionRequest for creating new permission
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Resource    string `json:"resource" binding:"required,min=3,max=50"`
	Action      string `json:"action" binding:"required,min=3,max=20"`
	Description string `json:"description" binding:"max=255"`
}

// UpdatePermissionRequest for updating permission
type UpdatePermissionRequest struct {
	Description string `json:"description" binding:"max=255"`
}

// Permission action constants
const (
	ActionRead   = "read"
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
	ActionList   = "list"
	ActionAssign = "assign"
	ActionClose  = "close"
)

// Permission resource constants
const (
	ResourceUsers       = "users"
	ResourceRoles       = "roles"
	ResourcePermissions = "permissions"
	ResourceProfile     = "profile"
	ResourceTickets     = "tickets"
)

// Common permission names
const (
	PermissionUsersRead   = "users.read"
	PermissionUsersCreate = "users.create"
	PermissionUsersUpdate = "users.update"
	PermissionUsersDelete = "users.delete"
	PermissionUsersList   = "users.list"

	PermissionRolesRead   = "roles.read"
	PermissionRolesCreate = "roles.create"
	PermissionRolesUpdate = "roles.update"
	PermissionRolesDelete = "roles.delete"
	PermissionRolesList   = "roles.list"
	PermissionRolesAssign = "roles.assign"

	PermissionPermissionsRead   = "permissions.read"
	PermissionPermissionsList   = "permissions.list"
	PermissionPermissionsAssign = "permissions.assign"

	PermissionProfileRead   = "profile.read"
	PermissionProfileUpdate = "profile.update"

	PermissionTicketsRead   = "tickets.read"
	PermissionTicketsCreate = "tickets.create"
	PermissionTicketsUpdate = "tickets.update"
	PermissionTicketsDelete = "tickets.delete"
	PermissionTicketsAssign = "tickets.assign"
	PermissionTicketsClose  = "tickets.close"
)
