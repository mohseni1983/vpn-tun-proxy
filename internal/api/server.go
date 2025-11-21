package api

import (
	"context"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/api/handlers"
	"github.com/alimohseni/vpn-tun-proxy/internal/api/middleware"
	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/hysteria"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Server represents the API server
type Server struct {
	config         *config.Config
	db             *database.DB
	logger         *logger.Logger
	hysteriaServer *hysteria.Server
	app            *fiber.App
}

// NewServer creates a new API server
func NewServer(cfg *config.Config, db *database.DB, log *logger.Logger, hs *hysteria.Server) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "VPN TUN Proxy API",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: customErrorHandler(log),
	})
	
	s := &Server{
		config:         cfg,
		db:             db,
		logger:         log,
		hysteriaServer: hs,
		app:            app,
	}
	
	s.setupMiddleware()
	s.setupRoutes()
	
	return s
}

// setupMiddleware configures middleware
func (s *Server) setupMiddleware() {
	// Recover from panics
	s.app.Use(recover.New())
	
	// CORS
	if s.config.Web.EnableCORS {
		s.app.Use(cors.New(cors.Config{
			AllowOrigins: "*",
			AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders: "Origin,Content-Type,Accept,Authorization",
		}))
	}
	
	// Request logging
	s.app.Use(middleware.NewLogger(s.logger))
}

// setupRoutes configures API routes
func (s *Server) setupRoutes() {
	// Serve static files
	if s.config.Web.StaticDir != "" {
		s.app.Static("/", s.config.Web.StaticDir)
	}
	
	// API routes
	api := s.app.Group("/api/v1")
	
	// Auth handlers
	authHandler := handlers.NewAuthHandler(s.config, s.db, s.logger)
	api.Post("/auth/login", authHandler.Login)
	api.Post("/auth/logout", authHandler.Logout)
	api.Get("/auth/me", middleware.AuthRequired(s.config.Web.JWTSecret), authHandler.Me)
	
	// Protected routes
	protected := api.Use(middleware.AuthRequired(s.config.Web.JWTSecret))
	
	// User management
	userHandler := handlers.NewUserHandler(s.db, s.logger, s.hysteriaServer)
	protected.Get("/users", userHandler.List)
	protected.Get("/users/:id", userHandler.Get)
	protected.Post("/users", userHandler.Create)
	protected.Put("/users/:id", userHandler.Update)
	protected.Delete("/users/:id", userHandler.Delete)
	protected.Get("/users/:id/stats", userHandler.GetStats)
	protected.Post("/users/:id/reset-traffic", userHandler.ResetTraffic)
	protected.Post("/users/:id/disconnect", userHandler.Disconnect)
	
	// Statistics
	statsHandler := handlers.NewStatsHandler(s.db, s.logger, s.hysteriaServer)
	protected.Get("/stats/overview", statsHandler.Overview)
	protected.Get("/stats/traffic", statsHandler.Traffic)
	protected.Get("/stats/users", statsHandler.Users)
	
	// Logs
	logHandler := handlers.NewLogHandler(s.db, s.logger)
	protected.Get("/logs/traffic", logHandler.Traffic)
	protected.Get("/logs/sessions", logHandler.Sessions)
	
	// System
	systemHandler := handlers.NewSystemHandler(s.config, s.db, s.logger, s.hysteriaServer)
	protected.Get("/system/status", systemHandler.Status)
	protected.Get("/system/health", systemHandler.Health)
	
	// Health check (public)
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now(),
		})
	})
}

// Start starts the API server
func (s *Server) Start() error {
	s.logger.Info("starting API server",
		logger.String("listen", s.config.Web.Listen),
	)
	
	return s.app.Listen(s.config.Web.Listen)
}

// Stop stops the API server
func (s *Server) Stop() error {
	s.logger.Info("stopping API server")
	return s.app.ShutdownWithContext(context.Background())
}

// customErrorHandler handles errors
func customErrorHandler(log *logger.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}
		
		log.LogAPIError(c.Method(), c.Path(), err, code)
		
		return c.Status(code).JSON(fiber.Map{
			"error": err.Error(),
			"code":  code,
		})
	}
}

