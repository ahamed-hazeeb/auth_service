// DESIGN PATTERN: Factory Pattern + Singleton-like
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config struct - Centralized configuration container
type Config struct {
	Port        string         // Server port
	Environment string         // dev/prod environment
	Database    DatabaseConfig // Database configuration (Composition)
	JWT         JWTConfig      // JWT security configuration (Composition)
	Cors        CorsConfig     // CORS settings (Composition)
}

// DatabaseConfig - Encapsulates database-related settings
type DatabaseConfig struct {
	Host     string // Database host
	Port     string // Database port
	Name     string // Database name
	User     string // Database user
	Password string // Database password
	SSLMode  string // SSL mode for secure connections
}

// JWTConfig - Encapsulates JWT token settings
type JWTConfig struct {
	Secret string // Secret key for signing JWT tokens
}

// CorsConfig - Encapsulates CORS policy settings
type CorsConfig struct {
	AllowedOrigins string // Allowed frontend domains
}

// LoadConfig - Factory method that creates and returns Config instance
func LoadConfig() *Config {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Factory method constructing the Config object
	return &Config{
		Port:        getEnv("PORT", "8001"), // Default to port 8001
		Environment: getEnv("ENVIRONMENT", "development"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "point_transfer"),
			User:     getEnv("DB_USER", "point_user"),
			Password: getEnv("DB_PASSWORD", "password123"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "fallback-secret-key"), // Important: Change in production!
		},
		Cors: CorsConfig{
			AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		},
	}
}

// getEnv - Helper function with fallback values (Default Pattern)
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// // getEnvInt - Type-safe environment variable reader
// func getEnvInt(key string, defaultValue int) int {
// 	if value := os.Getenv(key); value != "" {
// 		if intValue, err := strconv.Atoi(value); err == nil {
// 			return intValue
// 		}
// 	}
// 	return defaultValue
// }
