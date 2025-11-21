package hysteria

import (
	"net"
	"sync"
	"time"
)

// Client represents a connected Hysteria2 client
type Client struct {
	ID          string
	UserID      uint
	Username    string
	SessionID   uint
	IPAddress   string
	Conn        net.Conn
	ConnectedAt time.Time

	BytesSent     int64
	BytesReceived int64

	mu sync.RWMutex
}

// Close closes the client connection
func (c *Client) Close() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}

// UpdateTraffic updates traffic statistics
func (c *Client) UpdateTraffic(sent, received int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.BytesSent += sent
	c.BytesReceived += received
}

// GetTraffic returns current traffic statistics
func (c *Client) GetTraffic() (sent, received int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.BytesSent, c.BytesReceived
}

// Duration returns how long the client has been connected
func (c *Client) Duration() time.Duration {
	return time.Since(c.ConnectedAt)
}
