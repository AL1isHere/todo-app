package repository

import (
	"ms-user-management/internal/model"

	"gorm.io/gorm"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create new role
func (r *RoleRepository) Create(role *model.Role) error {
	return r.db.Create(role).Error
}

// GetAll roles with pagination
func (r *RoleRepository) GetAll(limit, offset int) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.Order("level ASC").Limit(limit).Offset(offset).Find(&roles).Error
	return roles, err
}

// GetByID role by ID
func (r *RoleRepository) GetByID(id int) (*model.Role, error) {
	var role model.Role
	err := r.db.First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// GetByName role by name
func (r *RoleRepository) GetByName(name string) (*model.Role, error) {
	var role model.Role
	err := r.db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// Update role
func (r *RoleRepository) Update(role *model.Role) error {
	return r.db.Save(role).Error
}

// Delete role
func (r *RoleRepository) Delete(id int) error {
	return r.db.Delete(&model.Role{}, id).Error
}

// Count total roles
func (r *RoleRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Role{}).Count(&count).Error
	return count, err
}

// GetRoleWithPermissions gets role with its permissions
func (r *RoleRepository) GetRoleWithPermissions(roleID int) (*model.RoleWithPermissions, error) {
	var role model.Role
	err := r.db.First(&role, roleID).Error
	if err != nil {
		return nil, err
	}

	var permissions []model.Permission
	err = r.db.Table("permissions").
		Joins("INNER JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	if err != nil {
		return nil, err
	}

	return &model.RoleWithPermissions{
		Role:        role,
		Permissions: permissions,
	}, nil
}

// AssignPermissions assigns permissions to a role
func (r *RoleRepository) AssignPermissions(roleID int, permissionIDs []int) error {
	// Start transaction
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing permissions for this role
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}

		// Insert new permissions
		for _, permID := range permissionIDs {
			rolePermission := model.RolePermission{
				RoleID:       roleID,
				PermissionID: permID,
			}
			if err := tx.Create(&rolePermission).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// RemovePermissions removes specific permissions from a role
func (r *RoleRepository) RemovePermissions(roleID int, permissionIDs []int) error {
	return r.db.Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).
		Delete(&model.RolePermission{}).Error
}

// GetPermissionsByRoleID gets all permissions for a role
func (r *RoleRepository) GetPermissionsByRoleID(roleID int) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Table("permissions").
		Joins("INNER JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	return permissions, err
}

// CheckRoleHasPermission checks if a role has a specific permission
func (r *RoleRepository) CheckRoleHasPermission(roleID int, permissionName string) (bool, error) {
	var count int64
	err := r.db.Table("role_permissions").
		Joins("INNER JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ? AND permissions.name = ?", roleID, permissionName).
		Count(&count).Error
	return count > 0, err
}
