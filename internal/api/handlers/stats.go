package handlers

import (
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/hysteria"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
)

// StatsHandler handles statistics endpoints
type StatsHandler struct {
	db             *database.DB
	logger         *logger.Logger
	hysteriaServer *hysteria.Server
}

// NewStatsHandler creates a new stats handler
func NewStatsHandler(db *database.DB, log *logger.Logger, hs *hysteria.Server) *StatsHandler {
	return &StatsHandler{
		db:             db,
		logger:         log,
		hysteriaServer: hs,
	}
}

// Overview returns overview statistics
func (h *StatsHandler) Overview(c *fiber.Ctx) error {
	activeCount, _ := h.db.GetActiveSessionCount()
	todayTraffic, _ := h.db.GetTotalTrafficToday()
	
	allUsers, _ := h.db.GetAllUsers()
	activeUsers, _ := h.db.GetActiveUsers()
	
	return c.JSON(fiber.Map{
		"active_sessions": activeCount,
		"total_users":     len(allUsers),
		"active_users":    len(activeUsers),
		"today_traffic":   todayTraffic,
		"timestamp":       time.Now(),
	})
}

// Traffic returns traffic statistics
func (h *StatsHandler) Traffic(c *fiber.Ctx) error {
	// Get time range from query params
	startTime := c.Query("start", time.Now().AddDate(0, 0, -7).Format(time.RFC3339))
	endTime := c.Query("end", time.Now().Format(time.RFC3339))
	
	start, _ := time.Parse(time.RFC3339, startTime)
	end, _ := time.Parse(time.RFC3339, endTime)
	
	// Get daily traffic
	dailyTraffic, err := h.db.GetDailyTraffic(nil, start, end)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch traffic data",
		})
	}
	
	return c.JSON(fiber.Map{
		"daily_traffic": dailyTraffic,
		"start_time":    start,
		"end_time":      end,
	})
}

// Users returns per-user statistics
func (h *StatsHandler) Users(c *fiber.Ctx) error {
	users, err := h.db.GetAllUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch users",
		})
	}
	
	var userStats []map[string]interface{}
	
	for _, user := range users {
		stats, _ := h.db.GetUserStatistics(user.ID)
		userStats = append(userStats, map[string]interface{}{
			"user_id":         user.ID,
			"username":        user.Username,
			"traffic_used":    user.TrafficUsed,
			"traffic_limit":   user.TrafficLimit,
			"total_sessions":  stats.TotalSessions,
			"active_sessions": stats.ActiveSessions,
		})
	}
	
	return c.JSON(userStats)
}

