package service

import (
	"errors"
	"ms-user-management/internal/model"
	"ms-user-management/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(req *model.CreateUserRequest) (*model.User, error) {
	// Check if user already exists
	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Validate and set role
	role := req.Role
	if role == "" {
		role = string(model.RoleCustomer) // Default role
	} else if !model.IsValidRole(role) {
		return nil, errors.New("invalid role: must be customer, agent, admin, or super_admin")
	}

	user := &model.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Name:     req.Name,
		Role:     role,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ValidateUser(req *model.ValidateUserRequest) (*model.ValidateUserResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &model.ValidateUserResponse{Valid: false}, nil
		}
		return nil, err
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return &model.ValidateUserResponse{Valid: false}, nil
	}

	return &model.ValidateUserResponse{
		Valid: true,
		User:  user,
	}, nil
}

func (s *UserService) GetUserByID(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}
