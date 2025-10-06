// DESIGN PATTERN: Repository Pattern + Data Mapper
package repositories

import (
	"auth-service/models"

	"gorm.io/gorm"
)

// UserRepository - Abstracts all database operations for User entity
type UserRepository struct {
	db *gorm.DB // Composition: HAS-A database connection
}

// NewUserRepository - Factory method for UserRepository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByEmail - Finds user by email address
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	// GORM query: SELECT * FROM users WHERE email = ? LIMIT 1
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err // Returns nil if user not found
	}
	return &user, nil
}

// FindByID - Finds user by unique identifier
func (r *UserRepository) FindByID(id string) (*models.User, error) {
	var user models.User
	// GORM query: SELECT * FROM users WHERE id = ? LIMIT 1
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create - Persists new user to database
func (r *UserRepository) Create(user *models.User) error {
	// GORM: INSERT INTO users (...) VALUES (...)
	return r.db.Create(user).Error
}

// Update - Updates existing user in database
func (r *UserRepository) Update(user *models.User) error {
	// GORM: UPDATE users SET ... WHERE id = ?
	return r.db.Save(user).Error
}

// UpdatePoints - Optimized update for just points field
func (r *UserRepository) UpdatePoints(userID string, points int) error {
	// GORM: UPDATE users SET points = ? WHERE id = ?
	return r.db.Model(&models.User{}).Where("id = ?", userID).Update("points", points).Error
}

// EmailExists - Checks if email is already registered
func (r *UserRepository) EmailExists(email string) (bool, error) {
	var count int64
	// GORM: SELECT COUNT(*) FROM users WHERE email = ?
	err := r.db.Model(&models.User{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil // True if email exists
}
