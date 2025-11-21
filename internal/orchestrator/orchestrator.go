package orchestrator

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/alimohseni/vpn-tun-proxy/internal/api"
	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/hysteria"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/alimohseni/vpn-tun-proxy/internal/proxy"
	"github.com/alimohseni/vpn-tun-proxy/internal/tun"
)

// Orchestrator coordinates all application components
type Orchestrator struct {
	config     *config.Config
	logger     *logger.Logger
	db         *database.DB
	tunDevice  *tun.Device
	tunHandler *tun.Handler
	proxyClient *proxy.Client
	hysteria   *hysteria.Server
	apiServer  *api.Server
	
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New creates a new orchestrator
func New(cfg *config.Config) (*Orchestrator, error) {
	ctx, cancel := context.WithCancel(context.Background())
	
	// Initialize logger
	log, err := logger.New(&cfg.Logging)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	
	o := &Orchestrator{
		config: cfg,
		logger: log,
		ctx:    ctx,
		cancel: cancel,
	}
	
	return o, nil
}

// Start starts all components
func (o *Orchestrator) Start() error {
	o.logger.Info("=== Starting VPN TUN Proxy ===")
	
	// 1. Initialize database
	o.logger.Info("initializing database...")
	db, err := database.New(&o.config.Database)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	o.db = db
	
	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	o.logger.Info("database initialized")
	
	// 2. Create TUN device
	o.logger.Info("creating TUN device...")
	tunDevice, err := tun.NewDevice(&o.config.TUN, o.logger)
	if err != nil {
		return fmt.Errorf("failed to create TUN device: %w", err)
	}
	o.tunDevice = tunDevice
	
	// Setup NAT if needed
	if err := tunDevice.SetupNAT(); err != nil {
		o.logger.Warn("failed to setup NAT", logger.Error(err))
	}
	o.logger.Info("TUN device created")
	
	// 3. Initialize proxy client
	o.logger.Info("initializing proxy client...")
	proxyClient, err := proxy.NewClient(&o.config.Proxy, o.logger)
	if err != nil {
		return fmt.Errorf("failed to initialize proxy client: %w", err)
	}
	o.proxyClient = proxyClient
	o.logger.Info("proxy client initialized")
	
	// 4. Create TUN handler
	o.logger.Info("creating TUN handler...")
	tunHandler := tun.NewHandler(tunDevice, proxyClient, db, o.logger)
	o.tunHandler = tunHandler
	
	if err := tunHandler.Start(); err != nil {
		return fmt.Errorf("failed to start TUN handler: %w", err)
	}
	o.logger.Info("TUN handler started")
	
	// 5. Start Hysteria2 server
	o.logger.Info("starting Hysteria2 server...")
	hysteriaServer, err := hysteria.NewServer(o.config, db, o.logger, tunHandler)
	if err != nil {
		return fmt.Errorf("failed to create Hysteria2 server: %w", err)
	}
	o.hysteria = hysteriaServer
	
	o.wg.Add(1)
	go func() {
		defer o.wg.Done()
		if err := hysteriaServer.Start(); err != nil {
			o.logger.Error("Hysteria2 server error", logger.Error(err))
		}
	}()
	o.logger.Info("Hysteria2 server started")
	
	// 6. Start API server
	o.logger.Info("starting API server...")
	apiServer := api.NewServer(o.config, db, o.logger, hysteriaServer)
	o.apiServer = apiServer
	
	o.wg.Add(1)
	go func() {
		defer o.wg.Done()
		if err := apiServer.Start(); err != nil {
			o.logger.Error("API server error", logger.Error(err))
		}
	}()
	o.logger.Info("API server started")
	
	o.logger.Info("=== VPN TUN Proxy started successfully ===")
	o.logger.Info("Web UI available at: http://localhost" + o.config.Web.Listen)
	o.logger.Info("Hysteria2 server listening on: " + o.config.Server.ListenAddr)
	
	return nil
}

// Stop stops all components gracefully
func (o *Orchestrator) Stop() error {
	o.logger.Info("=== Shutting down VPN TUN Proxy ===")
	
	o.cancel()
	
	// Stop components in reverse order
	if o.apiServer != nil {
		o.logger.Info("stopping API server...")
		o.apiServer.Stop()
	}
	
	if o.hysteria != nil {
		o.logger.Info("stopping Hysteria2 server...")
		o.hysteria.Stop()
	}
	
	if o.tunHandler != nil {
		o.logger.Info("stopping TUN handler...")
		o.tunHandler.Stop()
	}
	
	if o.proxyClient != nil {
		o.logger.Info("closing proxy client...")
		o.proxyClient.Close()
	}
	
	if o.tunDevice != nil {
		o.logger.Info("closing TUN device...")
		o.tunDevice.CleanupNAT()
		o.tunDevice.Close()
	}
	
	if o.db != nil {
		o.logger.Info("closing database...")
		o.db.Close()
	}
	
	// Wait for goroutines
	o.wg.Wait()
	
	// Close logger
	if o.logger != nil {
		o.logger.Sync()
	}
	
	o.logger.Info("=== VPN TUN Proxy shut down complete ===")
	
	return nil
}

// WaitForSignal waits for termination signal
func (o *Orchestrator) WaitForSignal() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	sig := <-sigChan
	o.logger.Info("received signal", logger.String("signal", sig.String()))
}

// Reload reloads configuration (if possible)
func (o *Orchestrator) Reload() error {
	o.logger.Info("reloading configuration...")
	
	// Load new configuration
	newConfig, err := config.Load("")
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	
	// TODO: Apply new configuration to components
	// This would require implementing reload methods on each component
	
	o.config = newConfig
	o.logger.Info("configuration reloaded")
	
	return nil
}

