// DESIGN PATTERN: Controller Pattern + Request Handler
package handlers

import (
	"auth-service/config"
	"auth-service/models"
	"auth-service/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthHandler - Handles HTTP requests for authentication
type AuthHandler struct {
	authService *services.AuthService // Composition: HAS-A business service
	config      *config.Config        // Composition: HAS-A configuration
}

// NewAuthHandler - Factory method with dependency injection
func NewAuthHandler(authService *services.AuthService, config *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		config:      config,
	}
}

// Register - HTTP handler for user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	// 1. REQUEST BINDING: Parse and validate JSON input
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request data",
			"details": err.Error(), // Development details
		})
		return
	}

	// 2. BUSINESS LOGIC: Delegate to service layer
	user, err := h.authService.Register(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(), // Business error
		})
		return
	}

	// 3. TOKEN GENERATION: Create JWT for new user
	token, err := h.authService.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate token",
		})
		return
	}

	// 4. RESPONSE: Return success with user data and token
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "User registered successfully",
		"data": models.AuthResponse{
			User:  user,  // User information
			Token: token, // JWT token
		},
	})
}

// Login - HTTP handler for user authentication
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	// 1. REQUEST VALIDATION
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// 2. AUTHENTICATION: Delegate to service
	user, err := h.authService.Login(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{ // 401 for auth failures
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 3. TOKEN GENERATION
	token, err := h.authService.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate token",
		})
		return
	}

	// 4. SUCCESS RESPONSE
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Login successful",
		"data": models.AuthResponse{
			User:  user,
			Token: token,
		},
	})
}

// GetUser - HTTP handler to get user by ID
func (h *AuthHandler) GetUser(c *gin.Context) {
	userID := c.Param("id") // Extract URL parameter

	user, err := h.authService.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// GetUserByEmail - HTTP handler to get user by email
func (h *AuthHandler) GetUserByEmail(c *gin.Context) {
	email := c.Param("email") // Extract URL parameter

	user, err := h.authService.GetUserByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

// UpdatePoints - HTTP handler to update user points
func (h *AuthHandler) UpdatePoints(c *gin.Context) {
	userID := c.Param("id")

	var req struct {
		Points int `json:"points" binding:"required,min=0"` // Validation: non-negative
	}

	// Request validation
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request data",
		})
		return
	}

	// Business logic delegation
	if err := h.authService.UpdateUserPoints(userID, req.Points); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update points",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Points updated successfully",
	})
}

// ValidateToken - HTTP handler for token validation
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	token := c.GetHeader("Authorization") // Extract from Authorization header
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Authorization token required",
		})
		return
	}

	// Remove "Bearer " prefix if present
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// Token validation
	user, err := h.authService.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Invalid token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}
