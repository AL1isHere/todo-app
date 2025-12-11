package main

import (
	"log"
	"ms-auth/internal/client"
	"ms-auth/internal/handler"
	"ms-auth/internal/jwt"
	"ms-auth/internal/service"
	customValidator "ms-auth/internal/validator"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "ms-auth/docs" // Swagger generated docs
)

// @title Auth Service API
// @version 1.0
// @description Authentication and Authorization microservice for Enterprise Ticketing System
// @termsOfService http://swagger.io/terms/

// @contact.name Damar (Backend Team)
// @contact.email damar@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get config from env
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	jwtExpiresIn := os.Getenv("JWT_EXPIRES_IN")
	if jwtExpiresIn == "" {
		jwtExpiresIn = "24h"
	}

	expiresIn, err := time.ParseDuration(jwtExpiresIn)
	if err != nil {
		log.Fatalf("Invalid JWT_EXPIRES_IN: %v", err)
	}

	internalToken := os.Getenv("INTERNAL_TOKEN")
	if internalToken == "" {
		log.Fatal("INTERNAL_TOKEN is required")
	}

	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		log.Fatal("USER_SERVICE_URL is required")
	}

	superAdminSecret := os.Getenv("SUPER_ADMIN_SECRET")
	if superAdminSecret == "" {
		log.Fatal("SUPER_ADMIN_SECRET is required")
	}

	// Initialize dependencies
	userClient := client.NewUserClient(userServiceURL, internalToken)
	jwtService := jwt.NewJWTService(jwtSecret, expiresIn)
	authService := service.NewAuthService(userClient, jwtService)
	authHandler := handler.NewAuthHandler(authService, superAdminSecret, jwtSecret)

	// Register custom validators
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		customValidator.RegisterCustomValidators(v)
	}

	// Setup Gin
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "ms-auth"})
	})

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Register routes
	authHandler.RegisterRoutes(r)

	// Start server with production settings
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0" // Default to accept external connections
	}
	
	addr := host + ":" + port
	log.Printf("Auth Service starting on %s", addr)
	
	// Use http.Server for better control over timeouts
	srv := &http.Server{
		Addr:           addr,
		Handler:        r,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}
	
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
