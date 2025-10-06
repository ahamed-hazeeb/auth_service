// DESIGN PATTERN: Service Layer + Business Delegate
package services

import (
	"auth-service/config"
	"auth-service/models"
	"auth-service/repositories"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// AuthService - Handles authentication business logic
type AuthService struct {
	userRepo *repositories.UserRepository // Composition: HAS-A repository
	config   *config.Config               // Composition: HAS-A configuration
}

// NewAuthService - Factory method with dependency injection
func NewAuthService(userRepo *repositories.UserRepository, config *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		config:   config,
	}
}

// Register - Business logic for user registration
func (s *AuthService) Register(req models.RegisterRequest) (*models.User, error) {
	// 1. VALIDATION: Check if user already exists
	exists, err := s.userRepo.EmailExists(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("user with this email already exists")
	}

	// 2. SECURITY: Hash password before storage
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to process password")
	}

	// 3. BUSINESS RULES: Create user with initial points
	user := &models.User{
		ID:        generateID(),           // Generate unique ID
		Name:      req.Name,               // User's name
		Email:     req.Email,              // User's email
		Password:  string(hashedPassword), // Securely stored password
		Points:    1000,                   // Business rule: start with 1000 points
		CreatedAt: time.Now(),             // Audit timestamp
		UpdatedAt: time.Now(),             // Audit timestamp
	}

	// 4. PERSISTENCE: Save to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// Login - Business logic for user authentication
func (s *AuthService) Login(req models.LoginRequest) (*models.User, error) {
	// 1. FIND USER: Get user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password") // Security: generic error message
	}

	// 2. PASSWORD VERIFICATION: Compare hashed password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password") // Security: generic error message
	}

	return user, nil
}

// GenerateToken - Creates JWT token for authenticated user
func (s *AuthService) GenerateToken(user *models.User) (string, error) {
	// JWT Claims - data embedded in the token
	claims := jwt.MapClaims{
		"user_id": user.ID,                               // User identifier
		"email":   user.Email,                            // User email
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // Expiration: 24 hours
		"iat":     time.Now().Unix(),                     // Issued at time
	}

	// Create and sign JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWT.Secret)) // Sign with secret key
}

// ValidateToken - Verifies and extracts user from JWT token
func (s *AuthService) ValidateToken(tokenString string) (*models.User, error) {
	// Parse and validate JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.Secret), nil // Return secret for verification
	})

	if err != nil {
		return nil, err // Token parsing failed
	}

	// Extract claims from valid token
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID, ok := claims["user_id"].(string) // Extract user_id from claims
		if !ok {
			return nil, errors.New("invalid token claims")
		}
		return s.userRepo.FindByID(userID) // Return user from database
	}

	return nil, errors.New("invalid token")
}

// GetUser - Business logic to get user by ID
func (s *AuthService) GetUser(userID string) (*models.User, error) {
	return s.userRepo.FindByID(userID)
}

// GetUserByEmail - Business logic to get user by email
func (s *AuthService) GetUserByEmail(email string) (*models.User, error) {
	return s.userRepo.FindByEmail(email)
}

// UpdateUserPoints - Business logic to update user points
func (s *AuthService) UpdateUserPoints(userID string, points int) error {
	return s.userRepo.UpdatePoints(userID, points)
}

// generateID - Utility function to generate unique user IDs
func generateID() string {
	return fmt.Sprintf("user_%d", time.Now().UnixNano()) // Unique ID based on timestamp
}
