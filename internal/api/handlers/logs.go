package handlers

import (
	"strconv"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
)

// LogHandler handles log endpoints
type LogHandler struct {
	db     *database.DB
	logger *logger.Logger
}

// NewLogHandler creates a new log handler
func NewLogHandler(db *database.DB, log *logger.Logger) *LogHandler {
	return &LogHandler{
		db:     db,
		logger: log,
	}
}

// Traffic returns traffic logs
func (h *LogHandler) Traffic(c *fiber.Ctx) error {
	// Parse query parameters
	userIDStr := c.Query("user_id")
	sessionIDStr := c.Query("session_id")
	startTimeStr := c.Query("start")
	endTimeStr := c.Query("end")
	limitStr := c.Query("limit", "100")
	
	var userID, sessionID *uint
	var startTime, endTime *time.Time
	
	if userIDStr != "" {
		id, _ := strconv.ParseUint(userIDStr, 10, 32)
		uid := uint(id)
		userID = &uid
	}
	
	if sessionIDStr != "" {
		id, _ := strconv.ParseUint(sessionIDStr, 10, 32)
		sid := uint(id)
		sessionID = &sid
	}
	
	if startTimeStr != "" {
		t, _ := time.Parse(time.RFC3339, startTimeStr)
		startTime = &t
	}
	
	if endTimeStr != "" {
		t, _ := time.Parse(time.RFC3339, endTimeStr)
		endTime = &t
	}
	
	limit, _ := strconv.Atoi(limitStr)
	
	logs, err := h.db.GetTrafficLogs(userID, sessionID, startTime, endTime, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch logs",
		})
	}
	
	return c.JSON(logs)
}

// Sessions returns session logs
func (h *LogHandler) Sessions(c *fiber.Ctx) error {
	sessions, err := h.db.GetActiveSessions()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch sessions",
		})
	}
	
	return c.JSON(sessions)
}

