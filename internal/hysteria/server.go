package hysteria

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"sync"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/database"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/alimohseni/vpn-tun-proxy/internal/tun"
)

// Server represents a Hysteria2 server instance
type Server struct {
	config     *config.Config
	db         *database.DB
	logger     *logger.Logger
	tunHandler *tun.Handler

	listener net.Listener
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup

	// Active clients
	clients    map[string]*Client
	clientsMux sync.RWMutex

	// IP pool for assigning to clients
	ipPool *IPPool
}

// NewServer creates a new Hysteria2 server
func NewServer(cfg *config.Config, db *database.DB, log *logger.Logger, tunHandler *tun.Handler) (*Server, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Create IP pool from TUN network
	ipPool, err := NewIPPool(cfg.TUN.Address)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create IP pool: %w", err)
	}

	s := &Server{
		config:     cfg,
		db:         db,
		logger:     log,
		tunHandler: tunHandler,
		ctx:        ctx,
		cancel:     cancel,
		clients:    make(map[string]*Client),
		ipPool:     ipPool,
	}

	return s, nil
}

// Start starts the Hysteria2 server
func (s *Server) Start() error {
	s.logger.Info("starting Hysteria2 server",
		logger.String("listen", s.config.Server.ListenAddr),
	)

	// Load TLS certificates
	cert, err := tls.LoadX509KeyPair(s.config.Server.TLSCert, s.config.Server.TLSKey)
	if err != nil {
		return fmt.Errorf("failed to load TLS certificates: %w", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
	}

	// Create listener
	listener, err := net.Listen("tcp", s.config.Server.ListenAddr)
	if err != nil {
		return fmt.Errorf("failed to create listener: %w", err)
	}

	s.listener = tls.NewListener(listener, tlsConfig)

	// NOTE: This is a simplified implementation
	// In a real implementation, you would integrate with the Hysteria2 library
	// which handles the QUIC protocol, obfuscation, authentication, etc.

	s.wg.Add(1)
	go s.acceptLoop()

	s.logger.Info("Hysteria2 server started")

	return nil
}

// Stop stops the Hysteria2 server
func (s *Server) Stop() error {
	s.logger.Info("stopping Hysteria2 server")

	s.cancel()

	if s.listener != nil {
		s.listener.Close()
	}

	// Close all client connections
	s.clientsMux.Lock()
	for _, client := range s.clients {
		client.Close()
	}
	s.clientsMux.Unlock()

	s.wg.Wait()

	s.logger.Info("Hysteria2 server stopped")

	return nil
}

// acceptLoop accepts incoming client connections
func (s *Server) acceptLoop() {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				return
			default:
				s.logger.Error("failed to accept connection", logger.Error(err))
				continue
			}
		}

		go s.handleClient(conn)
	}
}

// handleClient handles a new client connection
func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()

	// NOTE: In real Hysteria2 implementation, authentication would happen here
	// through the Hysteria2 protocol handshake

	// For this simplified version, we'll read authentication data
	authData := make([]byte, 256)
	n, err := conn.Read(authData)
	if err != nil {
		s.logger.Error("failed to read auth data", logger.Error(err))
		return
	}

	// Parse username:password (simplified)
	credentials := string(authData[:n])
	username, password := parseCredentials(credentials)

	// Authenticate user
	user, err := s.db.AuthenticateUser(username, password)
	if err != nil {
		s.logger.LogAuthFailure(username, clientAddr, err.Error())
		return
	}

	s.logger.LogAuthSuccess(username, clientAddr)

	// Assign IP address
	clientIP, err := s.ipPool.Allocate()
	if err != nil {
		s.logger.Error("failed to allocate IP", logger.Error(err))
		return
	}
	defer s.ipPool.Release(clientIP)

	// Create session
	session, err := s.db.CreateSession(user.ID, clientIP, clientAddr)
	if err != nil {
		s.logger.Error("failed to create session", logger.Error(err))
		return
	}

	// Register session with TUN handler
	s.tunHandler.RegisterSession(clientIP, user.ID, session.ID, user.Username)
	defer s.tunHandler.UnregisterSession(clientIP)

	// Create client object
	client := &Client{
		ID:        clientIP,
		UserID:    user.ID,
		Username:  user.Username,
		SessionID: session.ID,
		IPAddress: clientIP,
		Conn:      conn,
	}

	// Register client
	s.clientsMux.Lock()
	s.clients[clientIP] = client
	s.clientsMux.Unlock()

	defer func() {
		s.clientsMux.Lock()
		delete(s.clients, clientIP)
		s.clientsMux.Unlock()

		// Close session
		s.db.CloseSession(session.ID)

		s.logger.LogConnectionEnd(user.ID, user.Username, "", 0, 0)
	}()

	s.logger.LogConnectionStart(user.ID, user.Username, clientIP, clientAddr)

	// Handle client traffic
	// NOTE: In real implementation, this would integrate with Hysteria2's
	// traffic handling and forward packets to/from the TUN device
	s.serveClient(client)
}

// serveClient serves a connected client
func (s *Server) serveClient(client *Client) {
	// This is a placeholder for the actual Hysteria2 integration
	// In reality, Hysteria2 would handle:
	// 1. QUIC connection management
	// 2. Stream multiplexing
	// 3. Congestion control
	// 4. Obfuscation
	// 5. Traffic forwarding to/from TUN device

	buffer := make([]byte, 65535)

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		n, err := client.Conn.Read(buffer)
		if err != nil {
			return
		}

		// In real implementation, packets from client would be written to TUN
		// and packets from TUN would be sent back to client
		_ = n
	}
}

// GetActiveClients returns list of active clients
func (s *Server) GetActiveClients() []*Client {
	s.clientsMux.RLock()
	defer s.clientsMux.RUnlock()

	clients := make([]*Client, 0, len(s.clients))
	for _, client := range s.clients {
		clients = append(clients, client)
	}

	return clients
}

// DisconnectClient disconnects a specific client
func (s *Server) DisconnectClient(clientID string) error {
	s.clientsMux.Lock()
	defer s.clientsMux.Unlock()

	client, exists := s.clients[clientID]
	if !exists {
		return fmt.Errorf("client not found: %s", clientID)
	}

	client.Close()
	delete(s.clients, clientID)

	return nil
}

// DisconnectUser disconnects all sessions for a user
func (s *Server) DisconnectUser(userID uint) error {
	s.clientsMux.Lock()
	defer s.clientsMux.Unlock()

	for clientID, client := range s.clients {
		if client.UserID == userID {
			client.Close()
			delete(s.clients, clientID)
		}
	}

	return s.db.CloseUserSessions(userID)
}

// parseCredentials parses username:password format
func parseCredentials(data string) (string, string) {
	for i := 0; i < len(data); i++ {
		if data[i] == ':' {
			return data[:i], data[i+1:]
		}
	}
	return data, ""
}
