package service

import (
	"errors"
	"ms-auth/internal/client"
	"ms-auth/internal/jwt"
	"ms-auth/internal/model"
)

type AuthService struct {
	userClient *client.UserClient
	jwtService *jwt.JWTService
}

func NewAuthService(userClient *client.UserClient, jwtService *jwt.JWTService) *AuthService {
	return &AuthService{
		userClient: userClient,
		jwtService: jwtService,
	}
}

func (s *AuthService) Register(req *model.RegisterRequest) (*model.AuthResponse, error) {
	// Create user via User Management Service
	role := req.Role
	
	// SECURITY: Block super_admin creation via public registration
	// super_admin can ONLY be created via /auth/super endpoint
	if role == "super_admin" {
		return nil, errors.New("cannot create super_admin via public registration")
	}
	
	// Default to customer if role is empty or invalid
	if role == "" {
		role = "customer"
	}
	
	// Only allow customer, agent, admin (NOT super_admin)
	allowedRoles := map[string]bool{
		"customer": true,
		"agent":    true,
		"admin":    true,
	}
	
	if !allowedRoles[role] {
		// If role is not in allowed list, default to customer
		role = "customer"
	}
	
	createReq := &model.CreateUserRequest{
		Email:    req.Email,
		Username: req.Username,
		Password: req.Password,
		Name:     req.Name,
		LastName: req.LastName,
		Role:     role,
	}

	user, err := s.userClient.CreateUser(createReq)
	if err != nil {
		return nil, err
	}

	// Extract user ID from response
	userMap, ok := user.(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid user response")
	}

	userID, ok := userMap["id"].(float64)
	if !ok {
		return nil, errors.New("invalid user id")
	}

	email, ok := userMap["email"].(string)
	if !ok {
		return nil, errors.New("invalid user email")
	}

	userRole, ok := userMap["role"].(string)
	if !ok {
		userRole = role // Use the role from request if not in response
	}

	// Generate JWT token with role
	token, err := s.jwtService.GenerateToken(int(userID), email, userRole)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.AuthResponse, error) {
	// Validate user credentials via User Management Service
	validateReq := &model.ValidateUserRequest{
		Identifier: req.Identifier,
		Password:   req.Password,
	}

	result, err := s.userClient.ValidateUser(validateReq)
	if err != nil {
		return nil, err
	}

	if !result.Valid {
		return nil, errors.New("invalid credentials")
	}

	// Extract user info
	userMap, ok := result.User.(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid user response")
	}

	userID, ok := userMap["id"].(float64)
	if !ok {
		return nil, errors.New("invalid user id")
	}

	email, ok := userMap["email"].(string)
	if !ok {
		return nil, errors.New("invalid user email")
	}

	userRole, ok := userMap["role"].(string)
	if !ok {
		userRole = "customer" // Default to customer if role not found
	}

	// Generate JWT token with role
	token, err := s.jwtService.GenerateToken(int(userID), email, userRole)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  result.User,
	}, nil
}

func (s *AuthService) RegisterSuperAdmin(req *model.RegisterRequest) (*model.AuthResponse, error) {
	// Create super_admin user via User Management Service
	// Force role to be super_admin
	createReq := &model.CreateUserRequest{
		Email:    req.Email,
		Username: req.Username,
		Password: req.Password,
		Name:     req.Name,
		LastName: req.LastName,
		Role:     "super_admin", // Force super_admin role
	}

	user, err := s.userClient.CreateUser(createReq)
	if err != nil {
		return nil, err
	}

	// Extract user ID from response
	userMap, ok := user.(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid user response")
	}

	userID, ok := userMap["id"].(float64)
	if !ok {
		return nil, errors.New("invalid user id")
	}

	email, ok := userMap["email"].(string)
	if !ok {
		return nil, errors.New("invalid user email")
	}

	// Generate JWT token with super_admin role
	token, err := s.jwtService.GenerateToken(int(userID), email, "super_admin")
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  user,
	}, nil
}
