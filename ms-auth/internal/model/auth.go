package model

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required,min=3,max=50,notblank"`
	Password string `json:"password" binding:"required,min=6,notblank"`
	Name     string `json:"name" binding:"required,notblank"`
	LastName string `json:"last_name" binding:"required,notblank"`
	Role     string `json:"role" binding:"omitempty,oneof=customer agent admin super_admin"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"` // Can be email or username
	Password   string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	LastName string `json:"last_name"`
	Role     string `json:"role"` // customer, agent, admin, super_admin
}

type ValidateUserRequest struct {
	Identifier string `json:"identifier"` // Can be email or username
	Password   string `json:"password"`
}

type ValidateUserResponse struct {
	Valid bool        `json:"valid"`
	User  interface{} `json:"user,omitempty"`
}
