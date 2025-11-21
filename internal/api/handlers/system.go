package handlers

import (
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/hysteria"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
)

// SystemHandler handles system endpoints
type SystemHandler struct {
	config         *config.Config
	db             *database.DB
	logger         *logger.Logger
	hysteriaServer *hysteria.Server
}

// NewSystemHandler creates a new system handler
func NewSystemHandler(cfg *config.Config, db *database.DB, log *logger.Logger, hs *hysteria.Server) *SystemHandler {
	return &SystemHandler{
		config:         cfg,
		db:             db,
		logger:         log,
		hysteriaServer: hs,
	}
}

// Status returns system status
func (h *SystemHandler) Status(c *fiber.Ctx) error {
	activeClients := 0
	if h.hysteriaServer != nil {
		activeClients = len(h.hysteriaServer.GetActiveClients())
	}
	
	return c.JSON(fiber.Map{
		"status":         "running",
		"active_clients": activeClients,
		"uptime":         time.Since(time.Now()), // TODO: Track actual uptime
		"version":        "1.0.0",
	})
}

// Health returns health check status
func (h *SystemHandler) Health(c *fiber.Ctx) error {
	// Check database
	dbHealthy := true
	if err := h.db.HealthCheck(); err != nil {
		dbHealthy = false
	}
	
	status := "healthy"
	if !dbHealthy {
		status = "unhealthy"
	}
	
	return c.JSON(fiber.Map{
		"status":   status,
		"database": dbHealthy,
		"time":     time.Now(),
	})
}

