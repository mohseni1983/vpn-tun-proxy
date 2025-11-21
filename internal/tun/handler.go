package tun

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/alimohseni/vpn-tun-proxy/internal/proxy"
)

// Handler handles packet routing between TUN and proxy
type Handler struct {
	device     *Device
	proxy      *proxy.Client
	db         *database.DB
	logger     *logger.Logger
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	
	// Connection tracking
	connections map[string]*Connection
	connMutex   sync.RWMutex
	
	// Session mapping (IP -> User/Session)
	sessions    map[string]*SessionInfo
	sessionMux  sync.RWMutex
}

// SessionInfo contains user session information
type SessionInfo struct {
	UserID    uint
	SessionID uint
	Username  string
	IPAddress string
}

// Connection represents an active proxied connection
type Connection struct {
	Key        string
	SrcAddr    string
	DstAddr    string
	Protocol   string
	ProxyConn  net.Conn
	LastActive time.Time
	BytesSent  int64
	BytesRecv  int64
	SessionID  uint
	UserID     uint
}

// NewHandler creates a new packet handler
func NewHandler(device *Device, proxyClient *proxy.Client, db *database.DB, log *logger.Logger) *Handler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Handler{
		device:      device,
		proxy:       proxyClient,
		db:          db,
		logger:      log,
		ctx:         ctx,
		cancel:      cancel,
		connections: make(map[string]*Connection),
		sessions:    make(map[string]*SessionInfo),
	}
}

// Start starts the packet handler
func (h *Handler) Start() error {
	h.logger.Info("starting TUN packet handler")
	
	// Start packet reading loop
	h.wg.Add(1)
	go h.readLoop()
	
	// Start connection cleanup loop
	h.wg.Add(1)
	go h.cleanupLoop()
	
	return nil
}

// Stop stops the packet handler
func (h *Handler) Stop() error {
	h.logger.Info("stopping TUN packet handler")
	h.cancel()
	
	// Close all active connections
	h.connMutex.Lock()
	for _, conn := range h.connections {
		if conn.ProxyConn != nil {
			conn.ProxyConn.Close()
		}
	}
	h.connMutex.Unlock()
	
	h.wg.Wait()
	return nil
}

// RegisterSession registers a user session with an IP address
func (h *Handler) RegisterSession(ipAddr string, userID, sessionID uint, username string) {
	h.sessionMux.Lock()
	defer h.sessionMux.Unlock()
	
	h.sessions[ipAddr] = &SessionInfo{
		UserID:    userID,
		SessionID: sessionID,
		Username:  username,
		IPAddress: ipAddr,
	}
	
	h.logger.Info("session registered",
		logger.String("ip", ipAddr),
		logger.Uint("user_id", userID),
		logger.String("username", username),
	)
}

// UnregisterSession removes a session
func (h *Handler) UnregisterSession(ipAddr string) {
	h.sessionMux.Lock()
	defer h.sessionMux.Unlock()
	
	delete(h.sessions, ipAddr)
	
	h.logger.Info("session unregistered",
		logger.String("ip", ipAddr),
	)
}

// getSessionInfo retrieves session info for an IP address
func (h *Handler) getSessionInfo(ipAddr string) *SessionInfo {
	h.sessionMux.RLock()
	defer h.sessionMux.RUnlock()
	
	return h.sessions[ipAddr]
}

// readLoop continuously reads packets from TUN device
func (h *Handler) readLoop() {
	defer h.wg.Done()
	
	buffer := make([]byte, h.device.MTU()+100) // Extra space for headers
	
	for {
		select {
		case <-h.ctx.Done():
			return
		default:
		}
		
		// Read packet
		n, err := h.device.Read(buffer)
		if err != nil {
			if err == io.EOF {
				return
			}
			h.logger.Error("failed to read from TUN", logger.Error(err))
			continue
		}
		
		// Process packet
		packetData := make([]byte, n)
		copy(packetData, buffer[:n])
		
		go h.handlePacket(packetData)
	}
}

// handlePacket processes a single packet
func (h *Handler) handlePacket(data []byte) {
	// Parse packet
	packet, err := ParseIPv4Packet(data)
	if err != nil {
		h.logger.Debug("failed to parse packet", logger.Error(err))
		return
	}
	
	// Get session info
	session := h.getSessionInfo(packet.SrcIP.String())
	if session == nil {
		h.logger.Debug("no session found for packet",
			logger.String("src_ip", packet.SrcIP.String()),
		)
		return
	}
	
	// Handle based on protocol
	switch {
	case packet.IsTCP():
		h.handleTCPPacket(packet, session)
	case packet.IsUDP():
		h.handleUDPPacket(packet, session)
	case packet.IsICMP():
		h.handleICMPPacket(packet, session)
	default:
		h.logger.Debug("unsupported protocol",
			logger.Uint8("protocol", packet.Protocol),
		)
	}
}

// handleTCPPacket handles TCP packets
func (h *Handler) handleTCPPacket(packet *IPPacket, session *SessionInfo) {
	connKey := fmt.Sprintf("tcp:%s:%d->%s:%d",
		packet.SrcIP, packet.SrcPort, packet.DstIP, packet.DstPort)
	
	// Check if connection exists
	h.connMutex.RLock()
	conn, exists := h.connections[connKey]
	h.connMutex.RUnlock()
	
	if !exists {
		// Create new connection
		conn = h.createConnection(connKey, packet, session)
		if conn == nil {
			return
		}
	}
	
	// Forward packet through proxy
	if conn.ProxyConn != nil {
		n, err := conn.ProxyConn.Write(packet.Data)
		if err != nil {
			h.logger.Error("failed to write to proxy", logger.Error(err))
			h.closeConnection(connKey)
			return
		}
		
		conn.BytesSent += int64(n)
		conn.LastActive = time.Now()
		
		// Log traffic
		if h.logger != nil {
			h.logger.LogTraffic(map[string]interface{}{
				"user_id":    session.UserID,
				"session_id": session.SessionID,
				"protocol":   "tcp",
				"src_ip":     packet.SrcIP.String(),
				"src_port":   packet.SrcPort,
				"dst_ip":     packet.DstIP.String(),
				"dst_port":   packet.DstPort,
				"bytes":      n,
			})
		}
	}
}

// handleUDPPacket handles UDP packets
func (h *Handler) handleUDPPacket(packet *IPPacket, session *SessionInfo) {
	// UDP handling through SOCKS5 is more complex
	// For now, we'll use a simpler approach
	
	dstAddr := fmt.Sprintf("%s:%d", packet.DstIP, packet.DstPort)
	
	// Dial through proxy
	conn, err := h.proxy.Dial("udp", dstAddr)
	if err != nil {
		h.logger.Error("failed to dial UDP through proxy", logger.Error(err))
		return
	}
	defer conn.Close()
	
	// Send packet
	_, err = conn.Write(packet.Data[8:]) // Skip UDP header
	if err != nil {
		h.logger.Error("failed to send UDP packet", logger.Error(err))
		return
	}
	
	// Log traffic
	h.logger.LogTraffic(map[string]interface{}{
		"user_id":    session.UserID,
		"session_id": session.SessionID,
		"protocol":   "udp",
		"src_ip":     packet.SrcIP.String(),
		"src_port":   packet.SrcPort,
		"dst_ip":     packet.DstIP.String(),
		"dst_port":   packet.DstPort,
		"bytes":      len(packet.Data),
	})
}

// handleICMPPacket handles ICMP packets
func (h *Handler) handleICMPPacket(packet *IPPacket, session *SessionInfo) {
	// ICMP is typically not proxied through SOCKS5
	// Log and ignore for now
	h.logger.Debug("ICMP packet",
		logger.String("src", packet.SrcIP.String()),
		logger.String("dst", packet.DstIP.String()),
	)
}

// createConnection creates a new proxied connection
func (h *Handler) createConnection(key string, packet *IPPacket, session *SessionInfo) *Connection {
	dstAddr := fmt.Sprintf("%s:%d", packet.DstIP, packet.DstPort)
	
	// Dial through proxy
	proxyConn, err := h.proxy.Dial("tcp", dstAddr)
	if err != nil {
		h.logger.Error("failed to dial through proxy",
			logger.String("dst", dstAddr),
			logger.Error(err),
		)
		return nil
	}
	
	conn := &Connection{
		Key:        key,
		SrcAddr:    packet.GetSourceAddress(),
		DstAddr:    dstAddr,
		Protocol:   "tcp",
		ProxyConn:  proxyConn,
		LastActive: time.Now(),
		SessionID:  session.SessionID,
		UserID:     session.UserID,
	}
	
	// Store connection
	h.connMutex.Lock()
	h.connections[key] = conn
	h.connMutex.Unlock()
	
	h.logger.Debug("connection created",
		logger.String("key", key),
		logger.String("dst", dstAddr),
	)
	
	// Start reading responses
	go h.readProxyResponse(conn)
	
	return conn
}

// readProxyResponse reads responses from proxy and writes back to TUN
func (h *Handler) readProxyResponse(conn *Connection) {
	buffer := make([]byte, 65535)
	
	for {
		n, err := conn.ProxyConn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				h.logger.Debug("proxy connection closed",
					logger.String("key", conn.Key),
				)
			}
			h.closeConnection(conn.Key)
			return
		}
		
		conn.BytesRecv += int64(n)
		conn.LastActive = time.Now()
		
		// TODO: Construct proper IP/TCP packet and write back to TUN
		// This requires reconstructing the full packet with correct headers
	}
}

// closeConnection closes and removes a connection
func (h *Handler) closeConnection(key string) {
	h.connMutex.Lock()
	defer h.connMutex.Unlock()
	
	if conn, exists := h.connections[key]; exists {
		if conn.ProxyConn != nil {
			conn.ProxyConn.Close()
		}
		
		// Update database
		if h.db != nil && conn.SessionID > 0 {
			h.db.UpdateSessionTraffic(conn.SessionID, conn.BytesSent, conn.BytesRecv, 0, 0)
		}
		
		delete(h.connections, key)
		
		h.logger.Debug("connection closed",
			logger.String("key", key),
			logger.Int64("bytes_sent", conn.BytesSent),
			logger.Int64("bytes_recv", conn.BytesRecv),
		)
	}
}

// cleanupLoop periodically cleans up idle connections
func (h *Handler) cleanupLoop() {
	defer h.wg.Done()
	
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-h.ctx.Done():
			return
		case <-ticker.C:
			h.cleanupIdleConnections()
		}
	}
}

// cleanupIdleConnections closes connections that have been idle too long
func (h *Handler) cleanupIdleConnections() {
	h.connMutex.Lock()
	defer h.connMutex.Unlock()
	
	timeout := 5 * time.Minute
	now := time.Now()
	
	for key, conn := range h.connections {
		if now.Sub(conn.LastActive) > timeout {
			if conn.ProxyConn != nil {
				conn.ProxyConn.Close()
			}
			delete(h.connections, key)
			
			h.logger.Debug("idle connection cleaned up",
				logger.String("key", key),
			)
		}
	}
}

