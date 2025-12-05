package main

import (
	"log"
	"ms-gateway/internal/middleware"
	"ms-gateway/internal/proxy"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get config from env
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8000"
	}

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		log.Fatal("AUTH_SERVICE_URL is required")
	}

	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		log.Fatal("USER_SERVICE_URL is required")
	}

	// Initialize proxy
	serviceProxy := proxy.NewServiceProxy(authServiceURL, userServiceURL)

	// Setup Gin
	r := gin.Default()

	// Apply middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// Health check (no auth required)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "ms-gateway",
			"services": gin.H{
				"auth": authServiceURL,
				"user": userServiceURL,
			},
		})
	})

	// Auth routes (no JWT validation needed, auth service handles it)
	authGroup := r.Group("/auth")
	authGroup.Use(middleware.OptionalJWTAuth())
	{
		authGroup.Any("/*path", serviceProxy.HandleAuth)
	}

	// User routes (require JWT validation)
	userGroup := r.Group("/users")
	userGroup.Use(middleware.JWTAuth())
	{
		userGroup.Any("/*path", serviceProxy.HandleUser)
	}

	// Start server
	log.Printf("Gateway Service starting on port %s", port)
	log.Printf("Routing /auth/* -> %s", authServiceURL)
	log.Printf("Routing /users/* -> %s", userServiceURL)
	
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
