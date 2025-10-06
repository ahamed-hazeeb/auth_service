// DESIGN PATTERN: Data Transfer Object (DTO) + Entity Pattern
package models

import "time"

// User - Main entity representing a user in the system
type User struct {
	ID        string    `json:"id" gorm:"primaryKey"`              // Primary key
	Email     string    `json:"email" gorm:"uniqueIndex;not null"` // Unique email
	Name      string    `json:"name" gorm:"not null"`              // User's full name
	Password  string    `json:"-" gorm:"not null"`                 // Hidden from JSON responses
	Points    int       `json:"points" gorm:"default:1000"`        // Starting points: 1000
	CreatedAt time.Time `json:"created_at"`                        // Audit field
	UpdatedAt time.Time `json:"updated_at"`                        // Audit field
}

// LoginRequest - DTO for login API input
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`    // Must be valid email
	Password string `json:"password" binding:"required,min=6"` // Min 6 characters
}

// RegisterRequest - DTO for registration API input
type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2"`     // Min 2 characters
	Email    string `json:"email" binding:"required,email"`    // Must be valid email
	Password string `json:"password" binding:"required,min=6"` // Min 6 characters
}

// UpdatePointsRequest - DTO for updating user points
type UpdatePointsRequest struct {
	Points int `json:"points" binding:"required,min=0"` // Non-negative points
}

// AuthResponse - DTO for authentication API responses
type AuthResponse struct {
	User  *User  `json:"user"`  // User data
	Token string `json:"token"` // JWT token for authentication
}
