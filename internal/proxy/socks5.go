package proxy

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"golang.org/x/net/proxy"
)

// Client represents a SOCKS5 proxy client
type Client struct {
	config *config.ProxyConfig
	dialer proxy.Dialer
	logger *logger.Logger
	pool   *ConnectionPool
}

// NewClient creates a new SOCKS5 client
func NewClient(cfg *config.ProxyConfig, log *logger.Logger) (*Client, error) {
	if cfg.Type != "socks5" {
		return nil, fmt.Errorf("unsupported proxy type: %s", cfg.Type)
	}

	// Create SOCKS5 dialer
	var auth *proxy.Auth
	if cfg.Username != "" {
		auth = &proxy.Auth{
			User:     cfg.Username,
			Password: cfg.Password,
		}
	}

	dialer, err := proxy.SOCKS5("tcp", cfg.Address, auth, proxy.Direct)
	if err != nil {
		return nil, fmt.Errorf("failed to create SOCKS5 dialer: %w", err)
	}

	client := &Client{
		config: cfg,
		dialer: dialer,
		logger: log,
	}

	// Initialize connection pool
	client.pool = NewConnectionPool(10, client)

	return client, nil
}

// Dial establishes a connection through the SOCKS5 proxy
func (c *Client) Dial(network, address string) (net.Conn, error) {
	ctx := context.Background()
	timeout := time.Duration(c.config.Timeout) * time.Second
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	return c.DialContext(ctx, network, address)
}

// DialContext establishes a connection with context
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	// Try to use context-aware dialer if available
	if contextDialer, ok := c.dialer.(proxy.ContextDialer); ok {
		conn, err := contextDialer.DialContext(ctx, network, address)
		if err != nil {
			c.logger.Error("failed to dial through proxy",
				logger.String("network", network),
				logger.String("address", address),
				logger.Error(err),
			)
			return nil, err
		}
		return conn, nil
	}

	// Fallback to regular dialer
	conn, err := c.dialer.Dial(network, address)
	if err != nil {
		c.logger.Error("failed to dial through proxy",
			logger.String("network", network),
			logger.String("address", address),
			logger.Error(err),
		)
		return nil, err
	}

	return conn, nil
}

// DialTCP establishes a TCP connection through the proxy
func (c *Client) DialTCP(address string) (net.Conn, error) {
	return c.Dial("tcp", address)
}

// DialUDP establishes a UDP connection through the proxy
func (c *Client) DialUDP(address string) (net.Conn, error) {
	// Note: UDP over SOCKS5 requires SOCKS5 UDP ASSOCIATE
	// This is a simplified implementation
	return c.Dial("udp", address)
}

// HealthCheck performs a health check on the proxy
func (c *Client) HealthCheck() error {
	// Try to establish a connection to a known endpoint
	conn, err := c.Dial("tcp", "google.com:80")
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	conn.Close()
	return nil
}

// Close closes the client and cleans up resources
func (c *Client) Close() error {
	if c.pool != nil {
		c.pool.Close()
	}
	return nil
}

// GetPooledConnection gets a connection from the pool
func (c *Client) GetPooledConnection(address string) (net.Conn, error) {
	return c.pool.Get(address)
}

// ReturnConnection returns a connection to the pool
func (c *Client) ReturnConnection(address string, conn net.Conn) {
	c.pool.Put(address, conn)
}
