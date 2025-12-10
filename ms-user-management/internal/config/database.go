package config

import (
	"log"
	"ms-user-management/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(databaseURL string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate all tables
	if err := db.AutoMigrate(
		&model.Role{},
		&model.Permission{},
		&model.RolePermission{},
		&model.User{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database connected and migrated successfully")

	// Seed system roles if they don't exist
	seedSystemRoles(db)

	// Seed default permissions if they don't exist
	seedDefaultPermissions(db)

	return db
}

// seedSystemRoles creates default system roles
func seedSystemRoles(db *gorm.DB) {
	roles := []model.Role{
		{
			Name:         model.RoleCustomer,
			Description:  "Regular customer user",
			Level:        1,
			IsSystemRole: true,
		},
		{
			Name:         model.RoleAgent,
			Description:  "Support agent with ticket management access",
			Level:        2,
			IsSystemRole: true,
		},
		{
			Name:         model.RoleAdmin,
			Description:  "Administrator with full user management access",
			Level:        5,
			IsSystemRole: true,
		},
		{
			Name:         model.RoleSuperAdmin,
			Description:  "Super administrator with all permissions",
			Level:        10,
			IsSystemRole: true,
		},
	}

	for _, role := range roles {
		// Check if role already exists
		var existingRole model.Role
		if err := db.Where("name = ?", role.Name).First(&existingRole).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&role).Error; err != nil {
				log.Printf("Failed to seed role %s: %v", role.Name, err)
			} else {
				log.Printf("Seeded role: %s", role.Name)
			}
		}
	}
}

// seedDefaultPermissions creates default permissions
func seedDefaultPermissions(db *gorm.DB) {
	permissions := []model.Permission{
		// User permissions
		{Name: model.PermissionUsersRead, Resource: model.ResourceUsers, Action: model.ActionRead, Description: "Read user data"},
		{Name: model.PermissionUsersCreate, Resource: model.ResourceUsers, Action: model.ActionCreate, Description: "Create new user"},
		{Name: model.PermissionUsersUpdate, Resource: model.ResourceUsers, Action: model.ActionUpdate, Description: "Update user data"},
		{Name: model.PermissionUsersDelete, Resource: model.ResourceUsers, Action: model.ActionDelete, Description: "Delete user"},
		{Name: model.PermissionUsersList, Resource: model.ResourceUsers, Action: model.ActionList, Description: "List all users"},

		// Role permissions
		{Name: model.PermissionRolesRead, Resource: model.ResourceRoles, Action: model.ActionRead, Description: "Read role data"},
		{Name: model.PermissionRolesCreate, Resource: model.ResourceRoles, Action: model.ActionCreate, Description: "Create new role"},
		{Name: model.PermissionRolesUpdate, Resource: model.ResourceRoles, Action: model.ActionUpdate, Description: "Update role"},
		{Name: model.PermissionRolesDelete, Resource: model.ResourceRoles, Action: model.ActionDelete, Description: "Delete role"},
		{Name: model.PermissionRolesList, Resource: model.ResourceRoles, Action: model.ActionList, Description: "List all roles"},
		{Name: model.PermissionRolesAssign, Resource: model.ResourceRoles, Action: model.ActionAssign, Description: "Assign role to user"},

		// Permission permissions
		{Name: model.PermissionPermissionsRead, Resource: model.ResourcePermissions, Action: model.ActionRead, Description: "Read permission data"},
		{Name: model.PermissionPermissionsList, Resource: model.ResourcePermissions, Action: model.ActionList, Description: "List all permissions"},
		{Name: model.PermissionPermissionsAssign, Resource: model.ResourcePermissions, Action: model.ActionAssign, Description: "Assign permission to role"},

		// Profile permissions
		{Name: model.PermissionProfileRead, Resource: model.ResourceProfile, Action: model.ActionRead, Description: "Read own profile"},
		{Name: model.PermissionProfileUpdate, Resource: model.ResourceProfile, Action: model.ActionUpdate, Description: "Update own profile"},

		// Ticket permissions
		{Name: model.PermissionTicketsRead, Resource: model.ResourceTickets, Action: model.ActionRead, Description: "Read ticket"},
		{Name: model.PermissionTicketsCreate, Resource: model.ResourceTickets, Action: model.ActionCreate, Description: "Create ticket"},
		{Name: model.PermissionTicketsUpdate, Resource: model.ResourceTickets, Action: model.ActionUpdate, Description: "Update ticket"},
		{Name: model.PermissionTicketsDelete, Resource: model.ResourceTickets, Action: model.ActionDelete, Description: "Delete ticket"},
		{Name: model.PermissionTicketsAssign, Resource: model.ResourceTickets, Action: model.ActionAssign, Description: "Assign ticket"},
		{Name: model.PermissionTicketsClose, Resource: model.ResourceTickets, Action: model.ActionClose, Description: "Close ticket"},
	}

	for _, perm := range permissions {
		// Check if permission already exists
		var existingPerm model.Permission
		if err := db.Where("name = ?", perm.Name).First(&existingPerm).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&perm).Error; err != nil {
				log.Printf("Failed to seed permission %s: %v", perm.Name, err)
			} else {
				log.Printf("Seeded permission: %s", perm.Name)
			}
		}
	}

	// Assign permissions to roles
	assignDefaultPermissions(db)
}

// assignDefaultPermissions assigns default permissions to system roles
func assignDefaultPermissions(db *gorm.DB) {
	// Get role IDs
	var customerRole, agentRole, adminRole, superAdminRole model.Role
	db.Where("name = ?", model.RoleCustomer).First(&customerRole)
	db.Where("name = ?", model.RoleAgent).First(&agentRole)
	db.Where("name = ?", model.RoleAdmin).First(&adminRole)
	db.Where("name = ?", model.RoleSuperAdmin).First(&superAdminRole)

	// Customer permissions
	customerPerms := []string{
		model.PermissionProfileRead,
		model.PermissionProfileUpdate,
		model.PermissionTicketsRead,
		model.PermissionTicketsCreate,
	}
	assignPermissionsToRole(db, customerRole.ID, customerPerms)

	// Agent permissions
	agentPerms := []string{
		model.PermissionProfileRead,
		model.PermissionProfileUpdate,
		model.PermissionTicketsRead,
		model.PermissionTicketsCreate,
		model.PermissionTicketsUpdate,
		model.PermissionTicketsAssign,
		model.PermissionTicketsClose,
		model.PermissionUsersRead,
	}
	assignPermissionsToRole(db, agentRole.ID, agentPerms)

	// Admin permissions
	adminPerms := []string{
		model.PermissionProfileRead,
		model.PermissionProfileUpdate,
		model.PermissionUsersRead,
		model.PermissionUsersCreate,
		model.PermissionUsersUpdate,
		model.PermissionUsersList,
		model.PermissionRolesRead,
		model.PermissionRolesList,
		model.PermissionPermissionsRead,
		model.PermissionPermissionsList,
		model.PermissionTicketsRead,
		model.PermissionTicketsCreate,
		model.PermissionTicketsUpdate,
		model.PermissionTicketsAssign,
		model.PermissionTicketsClose,
	}
	assignPermissionsToRole(db, adminRole.ID, adminPerms)

	// Super Admin - all permissions
	var allPerms []model.Permission
	db.Find(&allPerms)
	for _, perm := range allPerms {
		assignPermissionToRole(db, superAdminRole.ID, perm.ID)
	}
}

// assignPermissionsToRole assigns multiple permissions to a role
func assignPermissionsToRole(db *gorm.DB, roleID int, permissionNames []string) {
	for _, permName := range permissionNames {
		var perm model.Permission
		if err := db.Where("name = ?", permName).First(&perm).Error; err == nil {
			assignPermissionToRole(db, roleID, perm.ID)
		}
	}
}

// assignPermissionToRole assigns a single permission to a role
func assignPermissionToRole(db *gorm.DB, roleID, permissionID int) {
	// Check if assignment already exists
	var existing model.RolePermission
	if err := db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&existing).Error; err == gorm.ErrRecordNotFound {
		rp := model.RolePermission{
			RoleID:       roleID,
			PermissionID: permissionID,
		}
		if err := db.Create(&rp).Error; err != nil {
			log.Printf("Failed to assign permission %d to role %d: %v", permissionID, roleID, err)
		}
	}
}
