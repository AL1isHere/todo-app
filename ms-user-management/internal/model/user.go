package model

import "time"

// UserRole enum (kept for backward compatibility)
type UserRole string

const (
	RoleCustomerEnum   UserRole = "customer"
	RoleAgentEnum      UserRole = "agent"
	RoleAdminEnum      UserRole = "admin"
	RoleSuperAdminEnum UserRole = "super_admin"
)

// IsValidRole checks if role is valid
func IsValidRole(role string) bool {
	switch UserRole(role) {
	case RoleCustomerEnum, RoleAgentEnum, RoleAdminEnum, RoleSuperAdminEnum:
		return true
	default:
		return false
	}
}

// User model with role_id (new RBAC system)
type User struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Email     string    `gorm:"column:email;uniqueIndex;not null" json:"email"`
	Username  string    `gorm:"column:username;uniqueIndex;not null" json:"username"`
	Password  string    `gorm:"column:password;not null" json:"-"`
	Name      string    `gorm:"column:name;not null" json:"name"`
	LastName  string    `gorm:"column:last_name;not null" json:"last_name"`
	Role      string    `gorm:"column:role;type:varchar(20);default:'customer';check:role IN ('customer','agent','admin','super_admin')" json:"role"` // Kept for backward compatibility
	RoleID    int       `gorm:"column:role_id;not null" json:"role_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

// UserWithRole includes user with role details
type UserWithRole struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	LastName  string    `json:"last_name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserWithPermissions includes user with role and permissions
type UserWithPermissions struct {
	ID          int          `json:"id"`
	Email       string       `json:"email"`
	Username    string       `json:"username"`
	Name        string       `json:"name"`
	LastName    string       `json:"last_name"`
	Role        Role         `json:"role"`
	Permissions []Permission `json:"permissions"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
	LastName string `json:"last_name" binding:"required"`
	Role     string `json:"role" binding:"omitempty,oneof=customer agent admin super_admin"` // Backward compatibility
	RoleID   int    `json:"role_id" binding:"omitempty,min=1"`                               // New RBAC
}

type ValidateUserRequest struct {
	Identifier string `json:"identifier" binding:"required"` // Can be email or username
	Password   string `json:"password" binding:"required"`
}

type ValidateUserResponse struct {
	Valid bool  `json:"valid"`
	User  *User `json:"user,omitempty"`
}

type UserResponse struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	RoleID    int       `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateUserRequest struct {
	Name     string `json:"name" binding:"omitempty,min=1"`
	LastName string `json:"last_name" binding:"omitempty"`
	Email    string `json:"email" binding:"omitempty,email"`
	RoleID   int    `json:"role_id" binding:"omitempty,min=1"`
}
