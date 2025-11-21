# Implementation Plan - Step by Step

## Overview
This document provides a detailed step-by-step implementation plan for the VPN TUN Proxy project.

## Prerequisites
- Go 1.21+
- Docker & Docker Compose
- Basic understanding of networking concepts
- Linux environment (for TUN device)

## Implementation Order

### Step 1: Project Bootstrap ✓
```bash
mkdir -p cmd/vpn-tun-proxy
mkdir -p internal/{config,hysteria,tun,proxy,database,api,logger,orchestrator}
mkdir -p internal/api/{handlers,middleware}
mkdir -p web/{static/{css,js},templates}
mkdir -p configs scripts
```

### Step 2: Core Configuration System
**Files to create:**
- `internal/config/config.go` - Main configuration structures
- `internal/config/loader.go` - Config file loading with Viper
- `configs/config.yaml.example` - Example configuration

**Key Structures:**
```go
type Config struct {
    Server    ServerConfig
    Hysteria  HysteriaConfig
    TUN       TUNConfig
    Proxy     ProxyConfig
    Database  DatabaseConfig
    Web       WebConfig
    Logging   LoggingConfig
}
```

### Step 3: Database Layer
**Files to create:**
- `internal/database/db.go` - Database connection & initialization
- `internal/database/models.go` - All data models
- `internal/database/users.go` - User CRUD operations
- `internal/database/logs.go` - Log operations
- `internal/database/migrations.go` - Auto-migrations

**Models:**
- User (with traffic limits, expiration)
- Session (active connections)
- TrafficLog (detailed traffic logs)
- Config (runtime configuration)

### Step 4: Logging System
**Files to create:**
- `internal/logger/logger.go` - Structured logging with Zap
- `internal/logger/traffic.go` - Traffic-specific logging

**Features:**
- Multiple log levels
- File and console output
- JSON structured logs
- Log rotation

### Step 5: SOCKS5 Client
**Files to create:**
- `internal/proxy/socks5.go` - SOCKS5 client implementation
- `internal/proxy/pool.go` - Connection pool management
- `internal/proxy/dialer.go` - Custom dialer with retry logic

**Features:**
- Connection pooling
- Authentication support
- Health checking
- Automatic reconnection
- Timeout handling

### Step 6: TUN Device Management
**Files to create:**
- `internal/tun/device.go` - TUN device creation
- `internal/tun/routing.go` - IP routing setup
- `internal/tun/handler.go` - Packet read/write
- `internal/tun/nat.go` - NAT rules (if needed)

**Key Functions:**
```go
func CreateTUN(name string, addr string, mtu int) (*Device, error)
func (d *Device) Read() ([]byte, error)
func (d *Device) Write(packet []byte) error
func (d *Device) SetupRouting() error
```

### Step 7: tun2proxy Integration
**Files to create:**
- `internal/tun/proxy.go` - Integration with tun2proxy logic
- `internal/tun/packet.go` - Packet parsing utilities

**Integration Strategy:**
Option A: Vendor tun2proxy code
```bash
# Fork and adapt tun2proxy
git subtree add --prefix internal/tun2proxy \
  https://github.com/tun2proxy/tun2proxy main --squash
```

Option B: Use as reference and implement key logic
- Packet parser (TCP/UDP/ICMP)
- Connection tracking
- SOCKS5 forwarding

### Step 8: Hysteria2 Server
**Files to create:**
- `internal/hysteria/server.go` - Hysteria2 server wrapper
- `internal/hysteria/auth.go` - Database-backed authentication
- `internal/hysteria/handler.go` - Traffic handling
- `internal/hysteria/accounting.go` - Traffic accounting

**Key Integration Points:**
```go
type AuthHandler struct {
    db *database.DB
}

func (h *AuthHandler) Authenticate(username, password string) bool {
    // Check against database
}

func (h *AuthHandler) OnConnect(clientID string, addr net.Addr) {
    // Create session
}

func (h *AuthHandler) OnDisconnect(clientID string) {
    // Close session, update traffic
}
```

### Step 9: API Server
**Files to create:**
- `internal/api/server.go` - HTTP server setup
- `internal/api/router.go` - Route definitions
- `internal/api/middleware/auth.go` - JWT authentication
- `internal/api/middleware/cors.go` - CORS handling
- `internal/api/middleware/logger.go` - Request logging
- `internal/api/handlers/auth.go` - Auth endpoints
- `internal/api/handlers/users.go` - User management
- `internal/api/handlers/logs.go` - Log queries
- `internal/api/handlers/stats.go` - Statistics
- `internal/api/handlers/system.go` - System management

**Endpoints Structure:**
```
/api/v1
├── /auth
│   ├── POST /login
│   ├── POST /logout
│   └── GET /me
├── /users
│   ├── GET /
│   ├── GET /:id
│   ├── POST /
│   ├── PUT /:id
│   └── DELETE /:id
├── /stats
│   ├── GET /overview
│   ├── GET /users/:id
│   └── GET /traffic
├── /logs
│   ├── GET /traffic
│   └── GET /connections
└── /system
    ├── GET /status
    └── GET /health
```

### Step 10: Orchestrator
**Files to create:**
- `internal/orchestrator/orchestrator.go` - Main coordinator

**Responsibilities:**
- Start/stop all components
- Handle graceful shutdown
- Component health monitoring
- Error recovery
- Signal handling

```go
type Orchestrator struct {
    config   *config.Config
    db       *database.DB
    logger   *logger.Logger
    hysteria *hysteria.Server
    tun      *tun.Device
    proxy    *proxy.Client
    api      *api.Server
    
    ctx      context.Context
    cancel   context.CancelFunc
    wg       sync.WaitGroup
}

func (o *Orchestrator) Start() error {
    // 1. Initialize database
    // 2. Create TUN device
    // 3. Start SOCKS5 client
    // 4. Start tun2proxy routing
    // 5. Start Hysteria2 server
    // 6. Start API server
}
```

### Step 11: Main Application
**Files to create:**
- `cmd/vpn-tun-proxy/main.go` - Entry point

**Features:**
- CLI flags parsing
- Configuration loading
- Orchestrator initialization
- Signal handling (SIGTERM, SIGINT)
- Graceful shutdown

### Step 12: Web UI
**Files to create:**
- `web/static/index.html` - Main page
- `web/static/css/style.css` - Styling
- `web/static/js/app.js` - Main application logic
- `web/static/js/api.js` - API client
- `web/static/js/charts.js` - Chart initialization

**Pages:**
1. Dashboard - Overview statistics
2. Users - User management
3. Connections - Active sessions
4. Logs - Traffic logs
5. Settings - Configuration

**Tech Stack:**
- Pure JavaScript (or Vue.js/React)
- Bootstrap 5 / Tailwind CSS
- Chart.js for visualizations
- Fetch API for requests

### Step 13: Docker Configuration
**Files to create:**
- `Dockerfile` - Multi-stage build
- `docker-compose.yml` - Service definition
- `scripts/entrypoint.sh` - Container startup script
- `.dockerignore` - Exclude files

**Key Considerations:**
- Use multi-stage build for smaller image
- Include necessary network tools
- Set proper capabilities (CAP_NET_ADMIN)
- Mount TUN device
- Volume for data persistence

### Step 14: Build System
**Files to create:**
- `Makefile` - Build automation
- `go.mod` - Dependencies
- `.gitignore` - Exclude files

**Make Targets:**
```makefile
build:       Build the binary
run:         Run locally
docker:      Build Docker image
docker-run:  Run in Docker
test:        Run tests
lint:        Run linters
clean:       Clean build artifacts
```

### Step 15: Documentation
**Files to create:**
- `README.md` - Project overview and setup
- `ARCHITECTURE.md` - ✓ Already created
- `API.md` - API documentation
- `DEPLOYMENT.md` - Deployment guide
- `TROUBLESHOOTING.md` - Common issues

### Step 16: Testing
**Files to create:**
- `*_test.go` files for each package
- Integration tests
- Load tests

**Test Coverage:**
- Unit tests for core logic
- Integration tests for components
- End-to-end tests for complete flow

## Critical Implementation Details

### TUN Device Setup
```bash
# In container entrypoint
ip tuntap add mode tun dev tun0
ip addr add 10.0.0.1/24 dev tun0
ip link set dev tun0 up
iptables -t nat -A POSTROUTING -s 10.0.0.0/24 -j MASQUERADE
```

### Packet Flow
```
Hysteria2 Client (10.0.0.2)
    ↓
Hysteria2 Server (receives encrypted UDP)
    ↓
Decrypts and forwards to TUN device (10.0.0.1)
    ↓
TUN Device (read IP packets)
    ↓
Packet Parser (extract TCP/UDP)
    ↓
SOCKS5 Client (forward to upstream)
    ↓
Upstream Proxy
    ↓
Internet
```

### Traffic Accounting
```go
// On every packet
func (h *Handler) OnTraffic(userID uint, bytesUp, bytesDown int64) {
    user := h.db.GetUser(userID)
    user.TrafficUsed += bytesUp + bytesDown
    
    if user.TrafficUsed >= user.TrafficLimit {
        h.hysteria.DisconnectUser(userID)
    }
    
    h.db.UpdateUser(user)
    h.logger.LogTraffic(userID, bytesUp, bytesDown)
}
```

## Development Workflow

1. **Start with local development** (without Docker)
2. **Test each component independently**
3. **Integrate components incrementally**
4. **Containerize after local testing**
5. **Perform load testing**
6. **Security audit**
7. **Production deployment**

## Testing Strategy

### Unit Tests
- Each package has `*_test.go` files
- Mock external dependencies
- Test error cases

### Integration Tests
- Test component interactions
- Use testcontainers for database
- Mock external services

### Load Tests
- Use Apache Bench or k6
- Test with multiple concurrent connections
- Monitor resource usage

### Security Tests
- SQL injection attempts
- XSS attempts
- Authentication bypass attempts
- Rate limiting verification

## Performance Targets

- **Latency:** < 50ms added latency
- **Throughput:** Support 100+ concurrent connections
- **Memory:** < 512MB under normal load
- **CPU:** < 50% on single core for 100 connections

## Deployment Checklist

- [ ] All tests passing
- [ ] Documentation complete
- [ ] Docker image builds successfully
- [ ] Environment variables documented
- [ ] Logging configured
- [ ] Monitoring setup
- [ ] Backup strategy defined
- [ ] Security hardening applied
- [ ] Performance tested
- [ ] Rollback procedure defined

## Maintenance Tasks

### Regular
- Log rotation
- Database cleanup (old logs)
- Certificate renewal
- Backup verification

### Monitoring
- Connection count
- Traffic volume
- Error rates
- Resource usage
- Upstream proxy health

## Future Enhancements

1. **Multi-upstream support** - Different proxies per user
2. **Load balancing** - Multiple upstream proxies
3. **Traffic shaping** - QoS per user
4. **GeoIP routing** - Route based on destination
5. **Prometheus metrics** - Advanced monitoring
6. **Clustering** - Multiple server instances
7. **IPv6 support** - Full IPv6 routing
8. **UDP support** - Full UDP proxying
9. **Plugin system** - Custom traffic handlers
10. **Web UI v2** - React/Vue SPA with real-time updates

