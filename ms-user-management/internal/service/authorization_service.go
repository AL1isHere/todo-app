package service

import (
	"errors"
	"ms-user-management/internal/model"
	"ms-user-management/internal/repository"
)

// AuthorizationService handles authorization logic
type AuthorizationService struct {
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
	permRepo *repository.PermissionRepository
}

func NewAuthorizationService(
	userRepo *repository.UserRepository,
	roleRepo *repository.RoleRepository,
	permRepo *repository.PermissionRepository,
) *AuthorizationService {
	return &AuthorizationService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		permRepo: permRepo,
	}
}

// CanViewUser checks if requester can view target user
// Rules:
// - User can always view themselves
// - Higher level role can view lower level roles
// - Same level role cannot view each other (except super_admin)
// - Super Admin can view everyone
func (s *AuthorizationService) CanViewUser(requesterID int, targetUserID int) (bool, error) {
	// User can always view themselves
	if requesterID == targetUserID {
		return true, nil
	}

	requester, err := s.userRepo.FindByID(requesterID)
	if err != nil {
		return false, errors.New("requester not found")
	}

	target, err := s.userRepo.FindByID(targetUserID)
	if err != nil {
		return false, errors.New("target user not found")
	}

	requesterRole, err := s.roleRepo.GetByID(requester.RoleID)
	if err != nil {
		return false, errors.New("requester role not found")
	}

	targetRole, err := s.roleRepo.GetByID(target.RoleID)
	if err != nil {
		return false, errors.New("target role not found")
	}

	// Super Admin can view everyone
	if requesterRole.Level == 10 { // Super Admin level
		return true, nil
	}

	// Higher level role can view lower level roles
	if requesterRole.Level > targetRole.Level {
		return true, nil
	}

	// Same level or lower cannot view
	return false, nil
}

// CanModifyUser checks if requester can modify target user
// Rules:
// - User can modify themselves (except role change)
// - Only higher level role can modify lower level roles
// - Super Admin can modify everyone
func (s *AuthorizationService) CanModifyUser(requesterID int, targetUserID int) (bool, error) {
	requester, err := s.userRepo.FindByID(requesterID)
	if err != nil {
		return false, errors.New("requester not found")
	}

	target, err := s.userRepo.FindByID(targetUserID)
	if err != nil {
		return false, errors.New("target user not found")
	}

	requesterRole, err := s.roleRepo.GetByID(requester.RoleID)
	if err != nil {
		return false, errors.New("requester role not found")
	}

	targetRole, err := s.roleRepo.GetByID(target.RoleID)
	if err != nil {
		return false, errors.New("target role not found")
	}

	// User can modify themselves
	if requesterID == targetUserID {
		return true, nil
	}

	// Super Admin can modify everyone
	if requesterRole.Level == 10 { // Super Admin level
		return true, nil
	}

	// Only higher level role can modify lower level roles
	if requesterRole.Level > targetRole.Level {
		return true, nil
	}

	// Same level or lower cannot modify
	return false, nil
}

// CanDeleteUser checks if requester can delete target user
// Rules:
// - Cannot delete yourself
// - Only higher level role can delete lower level roles
// - Super Admin can delete anyone (except other super_admin)
func (s *AuthorizationService) CanDeleteUser(requesterID int, targetUserID int) (bool, error) {
	// Cannot delete yourself
	if requesterID == targetUserID {
		return false, errors.New("cannot delete yourself")
	}

	requester, err := s.userRepo.FindByID(requesterID)
	if err != nil {
		return false, errors.New("requester not found")
	}

	target, err := s.userRepo.FindByID(targetUserID)
	if err != nil {
		return false, errors.New("target user not found")
	}

	requesterRole, err := s.roleRepo.GetByID(requester.RoleID)
	if err != nil {
		return false, errors.New("requester role not found")
	}

	targetRole, err := s.roleRepo.GetByID(target.RoleID)
	if err != nil {
		return false, errors.New("target role not found")
	}

	// Super Admin can delete anyone except other super_admin
	if requesterRole.Level == 10 { // Super Admin level
		if targetRole.Level == 10 { // Target is also super_admin
			return false, errors.New("cannot delete another super admin")
		}
		return true, nil
	}

	// Only higher level role can delete lower level roles
	if requesterRole.Level > targetRole.Level {
		return true, nil
	}

	// Same level or lower cannot delete
	return false, nil
}

// CanListUsers checks if requester can list users
// Rules:
// - Only Admin and Super Admin can list users
// - Admin sees only lower level roles (not super_admin)
// - Super Admin sees everyone
func (s *AuthorizationService) CanListUsers(requesterID int) (bool, error) {
	requester, err := s.userRepo.FindByID(requesterID)
	if err != nil {
		return false, errors.New("requester not found")
	}

	requesterRole, err := s.roleRepo.GetByID(requester.RoleID)
	if err != nil {
		return false, errors.New("requester role not found")
	}

	// Only Admin (level 5+) and Super Admin (level 10) can list users
	return requesterRole.Level >= 5, nil
}

// FilterUsersForRequester filters users based on requester's role level
// - Admin sees only lower level roles
// - Super Admin sees everyone
func (s *AuthorizationService) FilterUsersForRequester(requesterID int, users []*model.User) ([]*model.User, error) {
	requester, err := s.userRepo.FindByID(requesterID)
	if err != nil {
		return nil, errors.New("requester not found")
	}

	requesterRole, err := s.roleRepo.GetByID(requester.RoleID)
	if err != nil {
		return nil, errors.New("requester role not found")
	}

	// Super Admin sees everyone
	if requesterRole.Level == 10 {
		return users, nil
	}

	// Filter out users with higher level than requester
	filtered := make([]*model.User, 0)
	for _, user := range users {
		userRole, err := s.roleRepo.GetByID(user.RoleID)
		if err != nil {
			continue // Skip if role not found
		}

		// Include users with level equal or lower than requester
		// Admin (level 5) can see: customer (1), agent (2), admin (5)
		// Admin (level 5) CANNOT see: super_admin (10)
		if userRole.Level <= requesterRole.Level {
			filtered = append(filtered, user)
		}
	}

	return filtered, nil
}

// HasPermission checks if user has specific permission
func (s *AuthorizationService) HasPermission(userID int, permissionName string) (bool, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return false, errors.New("user not found")
	}

	// Get user's role with permissions
	roleWithPerms, err := s.roleRepo.GetRoleWithPermissions(user.RoleID)
	if err != nil {
		return false, errors.New("role not found")
	}

	// Check if permission exists in role
	for _, perm := range roleWithPerms.Permissions {
		if perm.Name == permissionName {
			return true, nil
		}
	}

	return false, nil
}
