package proxy

import (
	"net"
	"sync"
	"time"
)

// ConnectionPool manages a pool of reusable connections
type ConnectionPool struct {
	maxSize     int
	connections map[string][]*PooledConnection
	mu          sync.RWMutex
	client      *Client
	closed      bool
}

// PooledConnection wraps a connection with metadata
type PooledConnection struct {
	Conn      net.Conn
	LastUsed  time.Time
	UseCount  int
	CreatedAt time.Time
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxSize int, client *Client) *ConnectionPool {
	pool := &ConnectionPool{
		maxSize:     maxSize,
		connections: make(map[string][]*PooledConnection),
		client:      client,
	}

	// Start cleanup goroutine
	go pool.cleanupLoop()

	return pool
}

// Get retrieves a connection from the pool or creates a new one
func (p *ConnectionPool) Get(address string) (net.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil, ErrPoolClosed
	}

	// Try to get an existing connection
	if conns, ok := p.connections[address]; ok && len(conns) > 0 {
		// Get the last connection
		pooledConn := conns[len(conns)-1]
		p.connections[address] = conns[:len(conns)-1]

		// Update metadata
		pooledConn.LastUsed = time.Now()
		pooledConn.UseCount++

		return pooledConn.Conn, nil
	}

	// Create a new connection
	return p.client.Dial("tcp", address)
}

// Put returns a connection to the pool
func (p *ConnectionPool) Put(address string, conn net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		conn.Close()
		return
	}

	// Check if pool is full for this address
	if conns, ok := p.connections[address]; ok && len(conns) >= p.maxSize {
		conn.Close()
		return
	}

	// Add to pool
	pooledConn := &PooledConnection{
		Conn:      conn,
		LastUsed:  time.Now(),
		UseCount:  1,
		CreatedAt: time.Now(),
	}

	p.connections[address] = append(p.connections[address], pooledConn)
}

// Close closes all connections in the pool
func (p *ConnectionPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true

	for _, conns := range p.connections {
		for _, pooledConn := range conns {
			pooledConn.Conn.Close()
		}
	}

	p.connections = make(map[string][]*PooledConnection)
}

// cleanupLoop periodically removes stale connections
func (p *ConnectionPool) cleanupLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		p.cleanup()
	}
}

// cleanup removes connections that haven't been used recently
func (p *ConnectionPool) cleanup() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}

	maxIdleTime := 5 * time.Minute
	maxLifetime := 30 * time.Minute
	now := time.Now()

	for address, conns := range p.connections {
		var keep []*PooledConnection

		for _, pooledConn := range conns {
			// Check if connection is stale
			idleTime := now.Sub(pooledConn.LastUsed)
			lifetime := now.Sub(pooledConn.CreatedAt)

			if idleTime > maxIdleTime || lifetime > maxLifetime {
				pooledConn.Conn.Close()
				continue
			}

			keep = append(keep, pooledConn)
		}

		if len(keep) > 0 {
			p.connections[address] = keep
		} else {
			delete(p.connections, address)
		}
	}
}

// Stats returns pool statistics
func (p *ConnectionPool) Stats() map[string]int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	stats := make(map[string]int)
	total := 0

	for address, conns := range p.connections {
		stats[address] = len(conns)
		total += len(conns)
	}

	stats["total"] = total

	return stats
}
