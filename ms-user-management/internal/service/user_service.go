package service

import (
	"errors"
	"ms-user-management/internal/model"
	"ms-user-management/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo     *repository.UserRepository
	roleRepo *repository.RoleRepository
}

func NewUserService(repo *repository.UserRepository, roleRepo *repository.RoleRepository) *UserService {
	return &UserService{
		repo:     repo,
		roleRepo: roleRepo,
	}
}

func (s *UserService) CreateUser(req *model.CreateUserRequest) (*model.User, error) {
	// Check if email already exists
	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	// Check if username already exists
	existingUsername, _ := s.repo.FindByUsername(req.Username)
	if existingUsername != nil {
		return nil, errors.New("username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Determine role_id
	var roleID int
	if req.RoleID > 0 {
		// Use provided role_id (new RBAC way)
		role, err := s.roleRepo.GetByID(req.RoleID)
		if err != nil {
			return nil, errors.New("invalid role_id")
		}
		roleID = role.ID
	} else if req.Role != "" {
		// Use role string (backward compatibility)
		if !model.IsValidRole(req.Role) {
			return nil, errors.New("invalid role: must be customer, agent, admin, or super_admin")
		}
		role, err := s.roleRepo.GetByName(req.Role)
		if err != nil {
			return nil, errors.New("role not found")
		}
		roleID = role.ID
	} else {
		// Default to customer role
		role, err := s.roleRepo.GetByName(model.RoleCustomer)
		if err != nil {
			return nil, errors.New("default role not found")
		}
		roleID = role.ID
	}

	// Get role name for backward compatibility
	role, _ := s.roleRepo.GetByID(roleID)
	roleName := role.Name

	user := &model.User{
		Email:    req.Email,
		Username: req.Username,
		Password: string(hashedPassword),
		Name:     req.Name,
		LastName: req.LastName,
		Role:     roleName, // Backward compatibility
		RoleID:   roleID,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ValidateUser(req *model.ValidateUserRequest) (*model.ValidateUserResponse, error) {
	// Find user by email or username
	user, err := s.repo.FindByIdentifier(req.Identifier)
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

func (s *UserService) GetAllUsers(page, limit int) ([]*model.User, int64, error) {
	// Set defaults if not provided
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // Max 100 items per page
	}

	return s.repo.FindAll(page, limit)
}

// ChangeUserRole updates user's role (super_admin only)
func (s *UserService) ChangeUserRole(userID, newRoleID int) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Check if new role exists
	newRole, err := s.roleRepo.GetByID(newRoleID)
	if err != nil {
		return errors.New("role not found")
	}

	// Prevent downgrading super_admin (security measure)
	if user.Role == model.RoleSuperAdmin && newRole.Name != model.RoleSuperAdmin {
		return errors.New("cannot downgrade super_admin role")
	}

	// Update role
	user.RoleID = newRoleID
	user.Role = newRole.Name // Update string role for backward compatibility

	return s.repo.Update(user)
}

// GetUserWithRole gets user with role details
func (s *UserService) GetUserWithRole(userID int) (*model.UserWithRole, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	role, err := s.roleRepo.GetByID(user.RoleID)
	if err != nil {
		return nil, errors.New("role not found")
	}

	return &model.UserWithRole{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Name:      user.Name,
		LastName:  user.LastName,
		Role:      *role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// GetUserWithPermissions gets user with role and permissions
func (s *UserService) GetUserWithPermissions(userID int) (*model.UserWithPermissions, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	roleWithPerms, err := s.roleRepo.GetRoleWithPermissions(user.RoleID)
	if err != nil {
		return nil, errors.New("role not found")
	}

	return &model.UserWithPermissions{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		Name:        user.Name,
		LastName:    user.LastName,
		Role:        roleWithPerms.Role,
		Permissions: roleWithPerms.Permissions,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

// CheckUserPermission checks if user has a specific permission
func (s *UserService) CheckUserPermission(userID int, permissionName string) (bool, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return false, errors.New("user not found")
	}

	return s.roleRepo.CheckRoleHasPermission(user.RoleID, permissionName)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(userID int) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Prevent deleting super_admin (security measure)
	if user.Role == model.RoleSuperAdmin {
		return errors.New("cannot delete super_admin user")
	}

	return s.repo.Delete(userID)
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(userID int, req *model.UpdateUserRequest) (*model.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Update fields if provided
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Email != "" {
		// Check if email is already taken by another user
		existing, _ := s.repo.FindByEmail(req.Email)
		if existing != nil && existing.ID != userID {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}
	if req.RoleID > 0 {
		// Validate role exists
		role, err := s.roleRepo.GetByID(req.RoleID)
		if err != nil {
			return nil, errors.New("invalid role_id")
		}
		user.RoleID = req.RoleID
		user.Role = role.Name // Update string role for backward compatibility
	}

	err = s.repo.Update(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
