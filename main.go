// DESIGN PATTERN: Dependency Injection + Composition Root
package main

import (
	"auth-service/config"
	"auth-service/handlers"
	"auth-service/models"
	"auth-service/repositories"
	"auth-service/services"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// FACTORY PATTERN: Create configuration using factory method
	cfg := config.LoadConfig()

	// DATABASE CONNECTION: Using GORM with PostgreSQL
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	// DATABASE INITIALIZATION
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	//  DATABASE MIGRATION: Auto-create tables based on models
	db.AutoMigrate(&models.User{})

	//  DEPENDENCY INJECTION: Building the object graph
	// Repository Layer (Data Access)
	userRepo := repositories.NewUserRepository(db)

	// Service Layer (Business Logic)
	authService := services.NewAuthService(userRepo, cfg)

	// Handler Layer (HTTP Interface)
	authHandler := handlers.NewAuthHandler(authService, cfg)

	//  GIN CONFIGURATION: Web framework setup
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode) // Better performance in production
	}

	r := gin.Default()

	//  CORS MIDDLEWARE: Enable cross-origin requests
	setupCORS(r, cfg)

	//  ROUTE SETUP: Define API endpoints
	setupRoutes(r, authHandler)

	//  START SERVER
	log.Printf("Auth Service running on :%s in %s mode", cfg.Port, cfg.Environment)
	r.Run(":" + cfg.Port)
}

// setupCORS - Middleware for handling Cross-Origin Resource Sharing
func setupCORS(r *gin.Engine, cfg *config.Config) {
	r.Use(func(c *gin.Context) {
		// Set CORS headers for browser security
		c.Writer.Header().Set("Access-Control-Allow-Origin", cfg.Cors.AllowedOrigins)
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight OPTIONS requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204) // No Content
			return
		}
		c.Next()
	})
}

// setupRoutes - Router configuration (Front Controller Pattern)
func setupRoutes(r *gin.Engine, authHandler *handlers.AuthHandler) {
	// PUBLIC ROUTES: No authentication required
	r.POST("/register", authHandler.Register)      // User registration
	r.POST("/login", authHandler.Login)            // User login
	r.POST("/validate", authHandler.ValidateToken) // Token validation

	// USER ROUTES: User management endpoints
	r.GET("/users/:id", authHandler.GetUser)                 // Get user by ID
	r.GET("/users/email/:email", authHandler.GetUserByEmail) // Get user by email
	r.PUT("/users/:id/points", authHandler.UpdatePoints)     // Update user points
}
