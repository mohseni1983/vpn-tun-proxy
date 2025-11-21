package handlers

import (
	"github.com/alimohseni/vpn-tun-proxy/internal/api/middleware"
	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	config *config.Config
	db     *database.DB
	logger *logger.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(cfg *config.Config, db *database.DB, log *logger.Logger) *AuthHandler {
	return &AuthHandler{
		config: cfg,
		db:     db,
		logger: log,
	}
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Token    string `json:"token"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// Login handles user login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	// Check if it's admin login
	if req.Username == h.config.Web.AdminUsername {
		if req.Password != h.config.Web.AdminPassword {
			h.logger.LogAuthFailure(req.Username, c.IP(), "invalid password")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid credentials",
			})
		}
		
		// Generate token
		token, err := middleware.GenerateToken(0, req.Username, "admin", h.config.Web.JWTSecret)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to generate token",
			})
		}
		
		h.logger.LogAuthSuccess(req.Username, c.IP())
		
		return c.JSON(LoginResponse{
			Token:    token,
			UserID:   0,
			Username: req.Username,
			Role:     "admin",
		})
	}
	
	// Regular user login (if needed)
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "invalid credentials",
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// In a stateless JWT system, logout is typically handled client-side
	// by deleting the token. Server-side logout would require token blacklisting.
	return c.JSON(fiber.Map{
		"message": "logged out successfully",
	})
}

// Me returns current user information
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	username := c.Locals("username").(string)
	role := c.Locals("role").(string)
	
	return c.JSON(fiber.Map{
		"user_id":  userID,
		"username": username,
		"role":     role,
	})
}

// hashPassword hashes a password
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

