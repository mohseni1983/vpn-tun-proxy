# VPN TUN Proxy - Architecture & Implementation Plan

## Project Overview

A comprehensive Go-based VPN solution that combines:
- **Hysteria2** server for high-performance client connections
- **TUN interface** for network layer traffic routing
- **tun2proxy** for routing TUN traffic to upstream proxies
- **SOCKS5 client** for upstream proxy connections
- **Web UI** for user management, logs, and monitoring
- **Docker** deployment with single binary

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Docker Container                         │
│  ┌───────────────────────────────────────────────────────┐  │
│  │                   Main Go Application                  │  │
│  │                                                        │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌────────────┐  │  │
│  │  │   Web UI     │  │    API       │  │   Auth     │  │  │
│  │  │   Server     │◄─┤   Handler    │◄─┤  Middleware│  │  │
│  │  │  (Fiber/Gin) │  │              │  │            │  │  │
│  │  └──────────────┘  └──────────────┘  └────────────┘  │  │
│  │                                                        │  │
│  │  ┌──────────────────────────────────────────────────┐ │  │
│  │  │          Hysteria2 Server                        │ │  │
│  │  │  - Client Authentication                         │ │  │
│  │  │  - UDP Transport                                 │ │  │
│  │  │  - Connection Management                         │ │  │
│  │  └───────────────┬──────────────────────────────────┘ │  │
│  │                  │                                     │  │
│  │                  ▼                                     │  │
│  │  ┌──────────────────────────────────────────────────┐ │  │
│  │  │          TUN Interface Manager                   │ │  │
│  │  │  - Create/Configure TUN device                   │ │  │
│  │  │  - IP routing and NAT                            │ │  │
│  │  │  - Traffic forwarding                            │ │  │
│  │  └───────────────┬──────────────────────────────────┘ │  │
│  │                  │                                     │  │
│  │                  ▼                                     │  │
│  │  ┌──────────────────────────────────────────────────┐ │  │
│  │  │          tun2proxy Core                          │ │  │
│  │  │  - Read packets from TUN                         │ │  │
│  │  │  - Parse TCP/UDP packets                         │ │  │
│  │  │  - Route to SOCKS5 client                        │ │  │
│  │  └───────────────┬──────────────────────────────────┘ │  │
│  │                  │                                     │  │
│  │                  ▼                                     │  │
│  │  ┌──────────────────────────────────────────────────┐ │  │
│  │  │          SOCKS5 Client                           │ │  │
│  │  │  - Connect to upstream proxy                     │ │  │
│  │  │  - Handle TCP/UDP forwarding                     │ │  │
│  │  │  - Connection pooling                            │ │  │
│  │  └──────────────────────────────────────────────────┘ │  │
│  │                                                        │  │
│  │  ┌──────────────────────────────────────────────────┐ │  │
│  │  │          Database Layer (SQLite/PostgreSQL)      │ │  │
│  │  │  - Users                                         │ │  │
│  │  │  - Sessions                                      │ │  │
│  │  │  - Traffic logs                                  │ │  │
│  │  │  - Configuration                                 │ │  │
│  │  └──────────────────────────────────────────────────┘ │  │
│  └────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
                  Upstream SOCKS5 Proxy
```

## Project Structure

```
vpn-tun-proxy/
├── cmd/
│   └── vpn-tun-proxy/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   ├── config.go              # Configuration structures
│   │   └── loader.go              # Config file loading
│   ├── hysteria/
│   │   ├── server.go              # Hysteria2 server wrapper
│   │   ├── client.go              # Client connection handler
│   │   └── auth.go                # Authentication logic
│   ├── tun/
│   │   ├── device.go              # TUN device creation/management
│   │   ├── routing.go             # IP routing configuration
│   │   └── handler.go             # Packet handling
│   ├── proxy/
│   │   ├── socks5.go              # SOCKS5 client implementation
│   │   ├── pool.go                # Connection pool
│   │   └── router.go              # Traffic routing logic
│   ├── database/
│   │   ├── db.go                  # Database connection
│   │   ├── models.go              # Data models
│   │   ├── users.go               # User CRUD operations
│   │   └── logs.go                # Log operations
│   ├── api/
│   │   ├── server.go              # HTTP/API server
│   │   ├── handlers/
│   │   │   ├── auth.go            # Authentication endpoints
│   │   │   ├── users.go           # User management endpoints
│   │   │   ├── logs.go            # Log query endpoints
│   │   │   └── stats.go           # Statistics endpoints
│   │   └── middleware/
│   │       ├── auth.go            # JWT/session middleware
│   │       ├── cors.go            # CORS handling
│   │       └── logger.go          # Request logging
│   ├── logger/
│   │   ├── logger.go              # Logging system
│   │   └── traffic.go             # Traffic logging
│   └── orchestrator/
│       └── orchestrator.go        # Coordinates all components
├── web/
│   ├── static/
│   │   ├── css/
│   │   ├── js/
│   │   └── index.html
│   └── templates/
│       └── *.html
├── configs/
│   ├── config.yaml.example
│   └── hysteria2.yaml.example
├── scripts/
│   ├── setup-tun.sh              # TUN device setup script
│   └── entrypoint.sh             # Docker entrypoint
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Core Components

### 1. Configuration System

**File:** `internal/config/config.go`

```yaml
server:
  listen_addr: ":443"
  tls_cert: "/etc/certs/server.crt"
  tls_key: "/etc/certs/server.key"

hysteria2:
  obfs: "salamander"
  bandwidth:
    up: "100 mbps"
    down: "100 mbps"

tun:
  name: "tun0"
  address: "10.0.0.1/24"
  mtu: 1500
  dns:
    - "8.8.8.8"
    - "1.1.1.1"

upstream_proxy:
  type: "socks5"
  address: "upstream-proxy:1080"
  username: ""
  password: ""

database:
  type: "sqlite"  # or "postgres"
  path: "/data/vpn.db"
  # For PostgreSQL:
  # dsn: "postgres://user:pass@localhost/vpn"

web:
  listen: ":8080"
  admin_username: "admin"
  admin_password: "changeme"
  jwt_secret: "your-secret-key"

logging:
  level: "info"
  file: "/var/log/vpn-tun-proxy.log"
  traffic_log: true
```

### 2. Hysteria2 Server Integration

**Purpose:** Handle client connections with high performance UDP-based protocol

**Key Features:**
- Client authentication against database
- Connection state management
- Traffic accounting
- Session tracking

**Integration Points:**
- Uses official Hysteria2 library
- Custom authentication handler
- Traffic callbacks for logging
- Routes authenticated traffic to TUN interface

### 3. TUN Device Management

**Purpose:** Create and manage virtual network interface

**Key Features:**
- TUN device creation (using water or songgao/water library)
- IP address assignment
- Routing table configuration
- NAT rules (if needed)

**Challenges in Docker:**
- Requires `CAP_NET_ADMIN` capability
- Need `--device /dev/net/tun`
- May need privileged mode

### 4. tun2proxy Integration

**Purpose:** Route TUN traffic to SOCKS5 proxy

**Options:**
1. **Use tun2proxy as library:**
   - Fork/vendor the tun2proxy project
   - Integrate directly into Go code
   - Most control, single binary

2. **Use tun2proxy as binary:**
   - Run as subprocess
   - Simpler integration
   - Less control

**Recommendation:** Use as library for better integration

**Implementation:**
- Read packets from TUN device
- Parse IP packets (TCP/UDP)
- Forward through SOCKS5 client
- Handle responses back to TUN

### 5. SOCKS5 Client

**Purpose:** Connect to upstream proxy

**Features:**
- Connection pooling
- Automatic reconnection
- Support for authentication
- TCP and UDP support
- Health checking

**Libraries:**
- `golang.org/x/net/proxy` for SOCKS5
- Custom implementation for pooling

### 6. Database Layer

**Models:**

```go
type User struct {
    ID           uint      `json:"id"`
    Username     string    `json:"username"`
    Password     string    `json:"-"` // bcrypt hash
    Email        string    `json:"email"`
    Active       bool      `json:"active"`
    TrafficLimit int64     `json:"traffic_limit"` // bytes
    TrafficUsed  int64     `json:"traffic_used"`
    ExpiresAt    time.Time `json:"expires_at"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type Session struct {
    ID           uint      `json:"id"`
    UserID       uint      `json:"user_id"`
    IPAddress    string    `json:"ip_address"`
    ConnectedAt  time.Time `json:"connected_at"`
    DisconnectedAt *time.Time `json:"disconnected_at"`
    BytesSent    int64     `json:"bytes_sent"`
    BytesReceived int64    `json:"bytes_received"`
}

type TrafficLog struct {
    ID        uint      `json:"id"`
    UserID    uint      `json:"user_id"`
    SessionID uint      `json:"session_id"`
    Timestamp time.Time `json:"timestamp"`
    Protocol  string    `json:"protocol"`
    SrcIP     string    `json:"src_ip"`
    DstIP     string    `json:"dst_ip"`
    DstPort   int       `json:"dst_port"`
    Bytes     int64     `json:"bytes"`
}
```

**ORM:** GORM for database operations

### 7. Web UI & API

**Framework:** Fiber (fast) or Gin (popular)

**API Endpoints:**

```
Authentication:
POST   /api/auth/login
POST   /api/auth/logout
GET    /api/auth/me

User Management:
GET    /api/users
GET    /api/users/:id
POST   /api/users
PUT    /api/users/:id
DELETE /api/users/:id

Statistics:
GET    /api/stats/overview
GET    /api/stats/users/:id
GET    /api/stats/traffic

Logs:
GET    /api/logs/traffic
GET    /api/logs/connections

System:
GET    /api/system/status
GET    /api/system/config
PUT    /api/system/config
```

**Web UI Features:**
- Dashboard with statistics
- User management (CRUD)
- Real-time connection monitoring
- Traffic charts
- Log viewer
- Configuration editor

**Technology Stack:**
- Backend: Go (Fiber/Gin)
- Frontend: Vue.js/React or vanilla JS
- Charts: Chart.js or Apache ECharts
- UI Framework: Bootstrap or Tailwind CSS

### 8. Orchestrator

**Purpose:** Coordinate all components lifecycle

```go
type Orchestrator struct {
    config      *config.Config
    db          *database.DB
    hysteria    *hysteria.Server
    tun         *tun.Device
    proxy       *proxy.Client
    api         *api.Server
    logger      *logger.Logger
}

func (o *Orchestrator) Start() error
func (o *Orchestrator) Stop() error
func (o *Orchestrator) Reload() error
```

## Docker Configuration

### Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make gcc musl-dev linux-headers iptables

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN make build

FROM alpine:latest

RUN apk add --no-cache \
    iptables \
    iproute2 \
    ca-certificates

COPY --from=builder /app/bin/vpn-tun-proxy /usr/local/bin/
COPY --from=builder /app/configs /etc/vpn-tun-proxy/
COPY --from=builder /app/web /var/www/

RUN mkdir -p /data /var/log

EXPOSE 443/udp 8080/tcp

ENTRYPOINT ["/usr/local/bin/vpn-tun-proxy"]
CMD ["--config", "/etc/vpn-tun-proxy/config.yaml"]
```

### docker-compose.yml

```yaml
version: '3.8'

services:
  vpn-tun-proxy:
    build: .
    container_name: vpn-tun-proxy
    cap_add:
      - NET_ADMIN
    devices:
      - /dev/net/tun
    ports:
      - "443:443/udp"  # Hysteria2
      - "8080:8080/tcp"  # Web UI
    volumes:
      - ./configs:/etc/vpn-tun-proxy
      - ./data:/data
      - ./logs:/var/log
    environment:
      - CONFIG_PATH=/etc/vpn-tun-proxy/config.yaml
    restart: unless-stopped
```

## Implementation Phases

### Phase 1: Foundation (Days 1-2)
- [ ] Project structure setup
- [ ] Configuration system
- [ ] Database models and migrations
- [ ] Basic logging system
- [ ] Docker setup

### Phase 2: Core Networking (Days 3-5)
- [ ] TUN device creation and management
- [ ] Basic packet routing
- [ ] SOCKS5 client implementation
- [ ] tun2proxy integration
- [ ] Test traffic flow

### Phase 3: Hysteria2 Integration (Days 6-7)
- [ ] Hysteria2 server setup
- [ ] Authentication integration
- [ ] Connect Hysteria2 to TUN device
- [ ] Traffic accounting
- [ ] Session management

### Phase 4: API & Business Logic (Days 8-10)
- [ ] REST API endpoints
- [ ] User CRUD operations
- [ ] Authentication (JWT)
- [ ] Traffic logging
- [ ] Statistics aggregation

### Phase 5: Web UI (Days 11-13)
- [ ] Dashboard layout
- [ ] User management interface
- [ ] Statistics and charts
- [ ] Log viewer
- [ ] Configuration editor

### Phase 6: Testing & Polish (Days 14-15)
- [ ] Integration testing
- [ ] Performance testing
- [ ] Security audit
- [ ] Documentation
- [ ] Deployment scripts

## Key Dependencies

```go
require (
    // Web Framework
    github.com/gofiber/fiber/v2 v2.50.0
    
    // Hysteria2
    github.com/apernet/hysteria/core/v2 v2.x.x
    
    // TUN device
    github.com/songgao/water v0.0.0-20200317203138-2b4b6d7c09d8
    
    // SOCKS5
    golang.org/x/net v0.17.0
    
    // Database
    gorm.io/gorm v1.25.5
    gorm.io/driver/sqlite v1.5.4
    gorm.io/driver/postgres v1.5.4
    
    // Configuration
    github.com/spf13/viper v1.17.0
    
    // Logging
    go.uber.org/zap v1.26.0
    
    // Authentication
    github.com/golang-jwt/jwt/v5 v5.0.0
    golang.org/x/crypto v0.14.0
    
    // Utilities
    github.com/google/uuid v1.4.0
)
```

## Security Considerations

1. **Authentication:**
   - Strong password hashing (bcrypt)
   - JWT with expiration
   - Rate limiting on auth endpoints

2. **Network:**
   - TLS for Hysteria2
   - HTTPS for Web UI (optional reverse proxy)
   - Firewall rules in Docker

3. **Data:**
   - Encrypted database option
   - Secure credential storage
   - Audit logging

4. **Docker:**
   - Minimal privileges (drop unnecessary capabilities)
   - Read-only filesystem where possible
   - Non-root user (where possible)

## Performance Optimizations

1. **Connection Pooling:**
   - Reuse SOCKS5 connections
   - Connection limits per user

2. **Packet Processing:**
   - Efficient buffer management
   - Zero-copy where possible
   - Goroutine pool for packet handling

3. **Database:**
   - Prepared statements
   - Connection pooling
   - Periodic log rotation

4. **Caching:**
   - User data caching
   - Configuration caching
   - Statistics pre-aggregation

## Monitoring & Observability

1. **Metrics:**
   - Active connections
   - Traffic throughput
   - Error rates
   - CPU/Memory usage

2. **Logging:**
   - Structured logging (JSON)
   - Log levels
   - Log rotation
   - Optional syslog support

3. **Health Checks:**
   - HTTP health endpoint
   - Component status
   - Upstream proxy connectivity

## Next Steps

1. Review and approve this architecture
2. Set up development environment
3. Begin Phase 1 implementation
4. Iterate based on testing results

## Questions to Address

1. **Upstream Proxy:** Do you have a specific SOCKS5 proxy provider?
2. **Database:** Preference for SQLite (simpler) or PostgreSQL (scalable)?
3. **Web UI:** Preference for framework/library?
4. **Authentication:** User registration flow needed or admin-only creation?
5. **Traffic Limits:** How to handle exceeded quotas?
6. **Multi-tenancy:** Support for multiple upstream proxies per user?

