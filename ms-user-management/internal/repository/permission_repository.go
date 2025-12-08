package repository

import (
	"ms-user-management/internal/model"

	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// Create new permission
func (r *PermissionRepository) Create(permission *model.Permission) error {
	return r.db.Create(permission).Error
}

// GetAll permissions with pagination
func (r *PermissionRepository) GetAll(limit, offset int) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Order("resource ASC, action ASC").Limit(limit).Offset(offset).Find(&permissions).Error
	return permissions, err
}

// GetByID permission by ID
func (r *PermissionRepository) GetByID(id int) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.First(&permission, id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// GetByName permission by name
func (r *PermissionRepository) GetByName(name string) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.Where("name = ?", name).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// GetByResource gets all permissions for a resource
func (r *PermissionRepository) GetByResource(resource string) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Where("resource = ?", resource).Order("action ASC").Find(&permissions).Error
	return permissions, err
}

// GetByResourceAndAction gets permission by resource and action
func (r *PermissionRepository) GetByResourceAndAction(resource, action string) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.Where("resource = ? AND action = ?", resource, action).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// Update permission
func (r *PermissionRepository) Update(permission *model.Permission) error {
	return r.db.Save(permission).Error
}

// Delete permission
func (r *PermissionRepository) Delete(id int) error {
	return r.db.Delete(&model.Permission{}, id).Error
}

// Count total permissions
func (r *PermissionRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Permission{}).Count(&count).Error
	return count, err
}

// GetPermissionsByIDs gets multiple permissions by their IDs
func (r *PermissionRepository) GetPermissionsByIDs(ids []int) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Where("id IN ?", ids).Find(&permissions).Error
	return permissions, err
}

// GetRolesByPermissionID gets all roles that have a specific permission
func (r *PermissionRepository) GetRolesByPermissionID(permissionID int) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.Table("roles").
		Joins("INNER JOIN role_permissions ON roles.id = role_permissions.role_id").
		Where("role_permissions.permission_id = ?", permissionID).
		Find(&roles).Error
	return roles, err
}

// SearchPermissions searches permissions by name or resource
func (r *PermissionRepository) SearchPermissions(query string, limit, offset int) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Where("name ILIKE ? OR resource ILIKE ? OR description ILIKE ?",
		"%"+query+"%", "%"+query+"%", "%"+query+"%").
		Order("resource ASC, action ASC").
		Limit(limit).
		Offset(offset).
		Find(&permissions).Error
	return permissions, err
}
