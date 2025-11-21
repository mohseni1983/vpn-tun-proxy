package handlers

import (
	"strconv"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/hysteria"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
)

// UserHandler handles user management endpoints
type UserHandler struct {
	db             *database.DB
	logger         *logger.Logger
	hysteriaServer *hysteria.Server
}

// NewUserHandler creates a new user handler
func NewUserHandler(db *database.DB, log *logger.Logger, hs *hysteria.Server) *UserHandler {
	return &UserHandler{
		db:             db,
		logger:         log,
		hysteriaServer: hs,
	}
}

// CreateUserRequest represents a create user request
type CreateUserRequest struct {
	Username     string     `json:"username"`
	Password     string     `json:"password"`
	Email        string     `json:"email"`
	TrafficLimit int64      `json:"traffic_limit"`
	ExpiresAt    *time.Time `json:"expires_at"`
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	Email        *string    `json:"email"`
	Active       *bool      `json:"active"`
	TrafficLimit *int64     `json:"traffic_limit"`
	ExpiresAt    *time.Time `json:"expires_at"`
}

// List returns all users
func (h *UserHandler) List(c *fiber.Ctx) error {
	users, err := h.db.GetAllUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch users",
		})
	}
	
	return c.JSON(users)
}

// Get returns a specific user
func (h *UserHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	user, err := h.db.GetUser(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "user not found",
		})
	}
	
	return c.JSON(user)
}

// Create creates a new user
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	user, err := h.db.CreateUser(req.Username, req.Password, req.Email, req.TrafficLimit, req.ExpiresAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create user",
		})
	}
	
	h.logger.Info("user created",
		logger.String("username", user.Username),
		logger.Uint("user_id", user.ID),
	)
	
	return c.Status(fiber.StatusCreated).JSON(user)
}

// Update updates a user
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	user, err := h.db.GetUser(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "user not found",
		})
	}
	
	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	// Update fields
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Active != nil {
		user.Active = *req.Active
	}
	if req.TrafficLimit != nil {
		user.TrafficLimit = *req.TrafficLimit
	}
	if req.ExpiresAt != nil {
		user.ExpiresAt = req.ExpiresAt
	}
	
	if err := h.db.UpdateUser(user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update user",
		})
	}
	
	h.logger.Info("user updated",
		logger.String("username", user.Username),
		logger.Uint("user_id", user.ID),
	)
	
	return c.JSON(user)
}

// Delete deletes a user
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	// Disconnect user sessions first
	if h.hysteriaServer != nil {
		h.hysteriaServer.DisconnectUser(uint(id))
	}
	
	if err := h.db.DeleteUser(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete user",
		})
	}
	
	h.logger.Info("user deleted",
		logger.Uint("user_id", uint(id)),
	)
	
	return c.JSON(fiber.Map{
		"message": "user deleted successfully",
	})
}

// GetStats returns user statistics
func (h *UserHandler) GetStats(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	stats, err := h.db.GetUserStatistics(uint(id))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch statistics",
		})
	}
	
	return c.JSON(stats)
}

// ResetTraffic resets user traffic usage
func (h *UserHandler) ResetTraffic(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	if err := h.db.ResetUserTraffic(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to reset traffic",
		})
	}
	
	return c.JSON(fiber.Map{
		"message": "traffic reset successfully",
	})
}

// Disconnect disconnects all user sessions
func (h *UserHandler) Disconnect(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}
	
	if h.hysteriaServer != nil {
		if err := h.hysteriaServer.DisconnectUser(uint(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to disconnect user",
			})
		}
	}
	
	return c.JSON(fiber.Map{
		"message": "user disconnected successfully",
	})
}

