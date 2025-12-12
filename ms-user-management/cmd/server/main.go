package main

import (
	"log"
	"ms-user-management/internal/config"
	"ms-user-management/internal/handler"
	"ms-user-management/internal/middleware"
	"ms-user-management/internal/repository"
	"ms-user-management/internal/service"
	customValidator "ms-user-management/internal/validator"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "ms-user-management/docs" // Swagger generated docs
)

// @title User Management Service API
// @version 2.0
// @description User data management microservice with RBAC for Enterprise Ticketing System
// @termsOfService http://swagger.io/terms/

// @contact.name Arifin (Backend Team)
// @contact.email arifin@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8081
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @securityDefinitions.apikey InternalToken
// @in header
// @name X-Internal-Token
// @description Internal service-to-service token

// @schemes http https

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get config from env
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8081"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	internalToken := os.Getenv("INTERNAL_TOKEN")
	if internalToken == "" {
		log.Fatal("INTERNAL_TOKEN is required")
	}

	// Initialize database
	db := config.InitDB(databaseURL)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	permRepo := repository.NewPermissionRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, roleRepo)
	roleService := service.NewRoleService(roleRepo, permRepo, userRepo)
	permService := service.NewPermissionService(permRepo)
	authService := service.NewAuthorizationService(userRepo, roleRepo, permRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, authService)
	roleHandler := handler.NewRoleHandler(roleService)
	permHandler := handler.NewPermissionHandler(permService)

	// Initialize RBAC middleware (for permission-based access control)
	// Uncomment if you need permission-based middleware:
	// rbacMiddleware := middleware.NewRBACMiddleware(roleRepo)

	// Register custom validators
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		customValidator.RegisterCustomValidators(v)
	}

	// Setup Gin
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "ms-user-management",
			"version": "2.0",
			"rbac":    "enabled",
		})
	})

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ========================================================================
	// INTERNAL ROUTES (Protected by Internal Token)
	// ========================================================================
	internal := r.Group("/internal")
	internal.Use(middleware.InternalAuth(internalToken))
	{
		internal.POST("/users", userHandler.CreateUser)
		internal.POST("/users/validate", userHandler.ValidateUser)
	}

	// ========================================================================
	// PUBLIC ROUTES (Protected by JWT)
	// ========================================================================
	protected := r.Group("")
	protected.Use(middleware.JWTAuthWithRole(jwtSecret, userRepo, roleRepo))
	{
		// User routes (authenticated users)
		users := protected.Group("/users")
		{
			// /me routes must come before /:id to avoid parameter matching
			users.GET("/me", userHandler.GetMyProfile)                 // Get own profile
			users.GET("/me/permissions", userHandler.GetMyPermissions) // Get own permissions
			users.GET("/:id/with-role", userHandler.GetUserWithRole)   // Get user with role details
			users.GET("/:id", userHandler.GetUser)                     // Get user by ID
		}

		// ====================================================================
		// ADMIN ROUTES (Admin & Super Admin)
		// ====================================================================
		admin := protected.Group("")
		admin.Use(middleware.RequireAdmin())
		{
			// User management
			admin.GET("/users", userHandler.GetAllUsers)                        // List all users
			admin.PUT("/users/:id", userHandler.UpdateUser)                     // Update user
			admin.DELETE("/users/:id", userHandler.DeleteUser)                  // Delete user
			admin.GET("/users/:id/permissions", userHandler.GetUserPermissions) // Get user permissions
			admin.POST("/users", userHandler.CreateUserByAdmin)                 // Create user (customer/agent only)

			// Role read access (admin can view roles)
			admin.GET("/roles", roleHandler.GetAllRoles)     // List all roles
			admin.GET("/roles/:id", roleHandler.GetRoleByID) // Get role by ID
		}

		// ====================================================================
		// SUPER ADMIN ROUTES (Super Admin Only)
		// ====================================================================
		superAdmin := protected.Group("")
		superAdmin.Use(middleware.RequireSuperAdmin())
		{
			// Role management (create, update, delete)
			superAdmin.POST("/roles", roleHandler.CreateRole)                          // Create role
			superAdmin.GET("/roles/:id/details", roleHandler.GetRoleWithPermissions)   // Get role with permissions
			superAdmin.PUT("/roles/:id", roleHandler.UpdateRole)                       // Update role
			superAdmin.DELETE("/roles/:id", roleHandler.DeleteRole)                    // Delete role
			superAdmin.POST("/roles/:id/permissions", roleHandler.AssignPermissions)   // Assign permissions
			superAdmin.DELETE("/roles/:id/permissions", roleHandler.RemovePermissions) // Remove permissions
			superAdmin.GET("/roles/:id/permissions", roleHandler.GetRolePermissions)   // Get role permissions

			// Permission management
			permHandler.RegisterRoutes(superAdmin)

			// User role management
			superAdmin.PUT("/users/:id/role", userHandler.ChangeUserRole) // Change user role
		}

		// ====================================================================
		// PERMISSION-BASED ROUTES (Optional - for demonstration)
		// ====================================================================
		// Example: Using permission-based middleware
		// permissionBased := protected.Group("")
		// {
		// 	permissionBased.PUT("/users/:id",
		// 		rbacMiddleware.RequirePermission("users.update"),
		// 		userHandler.UpdateUser)
		// }
	}

	// Start server
	log.Println("================================================================================")
	log.Printf("🚀 User Management Service v2.0 (RBAC Enabled)")
	log.Printf("📡 Server starting on port %s", port)
	log.Printf("📚 Swagger UI: http://localhost:%s/swagger/index.html", port)
	log.Printf("❤️  Health Check: http://localhost:%s/health", port)
	log.Println("================================================================================")
	log.Println("🔐 RBAC Features:")
	log.Println("   ✓ Role-based access control")
	log.Println("   ✓ Permission-based access control")
	log.Println("   ✓ 4 default roles: customer, agent, admin, super_admin")
	log.Println("   ✓ 22 default permissions")
	log.Println("================================================================================")
	log.Println("📋 Protected Routes:")
	log.Println("   • GET /roles, GET /roles/:id   → Admin & Super Admin")
	log.Println("   • POST/PUT/DELETE /roles/*     → Super Admin only")
	log.Println("   • /permissions/*               → Super Admin only")
	log.Println("   • /users/:id/role              → Super Admin only")
	log.Println("   • POST /users                  → Admin & Super Admin (customer/agent only)")
	log.Println("   • /users/:id                   → Admin & Super Admin")
	log.Println("   • /users/me                    → Authenticated users (own profile)")
	log.Println("   • /users/me/*                  → Authenticated users (own data)")
	log.Println("================================================================================")

	// Server configuration for production
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0" // Accept external connections
	}

	addr := host + ":" + port
	log.Printf("🚀 User Management Service starting on %s", addr)

	srv := &http.Server{
		Addr:           addr,
		Handler:        r,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
