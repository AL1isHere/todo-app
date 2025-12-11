package main

import (
	"log"
	"ms-gateway/internal/middleware"
	"ms-gateway/internal/proxy"
	"net/http"
	"os"
	"time"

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
		authGroup.Any("", serviceProxy.HandleAuth)      // Handle /auth
		authGroup.Any("/*path", serviceProxy.HandleAuth) // Handle /auth/*
	}

	// User routes (require JWT validation)
	userGroup := r.Group("/users")
	userGroup.Use(middleware.JWTAuth())
	{
		userGroup.Any("", serviceProxy.HandleUser)      // Handle /users
		userGroup.Any("/*path", serviceProxy.HandleUser) // Handle /users/*
	}

	// Role routes (require JWT validation - admin/super_admin)
	roleGroup := r.Group("/roles")
	roleGroup.Use(middleware.JWTAuth())
	{
		roleGroup.Any("", serviceProxy.HandleUser)      // Handle /roles
		roleGroup.Any("/*path", serviceProxy.HandleUser) // Handle /roles/*
	}

	// Permission routes (require JWT validation - admin/super_admin)
	permissionGroup := r.Group("/permissions")
	permissionGroup.Use(middleware.JWTAuth())
	{
		permissionGroup.Any("", serviceProxy.HandleUser)      // Handle /permissions
		permissionGroup.Any("/*path", serviceProxy.HandleUser) // Handle /permissions/*
	}

	// Start server with production configuration
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0" // Accept external connections
	}
	
	addr := host + ":" + port
	log.Printf("Gateway Service starting on %s", addr)
	log.Printf("Routing /auth/* -> %s", authServiceURL)
	log.Printf("Routing /users/* -> %s", userServiceURL)
	log.Printf("Routing /roles/* -> %s", userServiceURL)
	log.Printf("Routing /permissions/* -> %s", userServiceURL)
	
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
