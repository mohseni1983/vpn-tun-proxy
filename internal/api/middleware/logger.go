package middleware

import (
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
)

// NewLogger creates a new logger middleware
func NewLogger(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		
		// Process request
		err := c.Next()
		
		// Log request
		duration := time.Since(start).Milliseconds()
		status := c.Response().StatusCode()
		
		log.LogRequest(
			c.Method(),
			c.Path(),
			c.IP(),
			status,
			duration,
		)
		
		return err
	}
}

