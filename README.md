# VPN TUN Proxy

A comprehensive Go-based VPN solution that combines **Hysteria2**, **TUN interface**, **tun2proxy**, and **SOCKS5 client** with a web-based management interface.

## Features

- ✅ **Hysteria2 Server** - High-performance UDP-based VPN protocol
- ✅ **TUN Interface** - Virtual network interface for routing traffic
- ✅ **tun2proxy Integration** - Route TUN traffic through upstream proxies
- ✅ **SOCKS5 Client** - Connect to upstream SOCKS5 proxies
- ✅ **User Management** - Complete user CRUD with traffic limits and expiration
- ✅ **Web Dashboard** - Modern web UI for management
- ✅ **Traffic Logging** - Detailed traffic logs and statistics
- ✅ **Session Management** - Track active connections
- ✅ **Docker Support** - Easy deployment with Docker
- ✅ **SQLite/PostgreSQL** - Flexible database options

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Docker Container                       │
│  ┌────────────────────────────────────────────────────┐ │
│  │              Main Go Application                    │ │
│  │                                                     │ │
│  │  Hysteria2 Server                                  │ │
│  │         ↓                                           │ │
│  │  TUN Device (10.0.0.1/24)                          │ │
│  │         ↓                                           │ │
│  │  Packet Router                                      │ │
│  │         ↓                                           │ │
│  │  SOCKS5 Client ──→ Upstream SOCKS5 Proxy          │ │
│  │         ↓                                           │ │
│  │  Internet                                           │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- An upstream SOCKS5 proxy server
- TLS certificates (or use self-signed)

### Installation

1. **Clone or create the project structure**:
```bash
cd vpn-tun-proxy
```

2. **Run setup script** (generates config and certificates):
```bash
chmod +x scripts/setup.sh
sudo ./scripts/setup.sh
```

3. **Edit configuration**:
```bash
nano configs/config.yaml
```

Important settings to change:
- `proxy.address` - Your upstream SOCKS5 proxy
- `web.admin_password` - Change from default
- `web.jwt_secret` - Change to a random string

4. **Start with Docker**:
```bash
make docker
make docker-run
```

Or manually:
```bash
docker-compose up -d
```

5. **Access Web UI**:
- Open browser: `http://localhost:8080`
- Login: `admin` / `changeme` (or your configured password)

## Configuration

See `configs/config.yaml.example` for full configuration options.

### Key Configuration Sections

#### Server
```yaml
server:
  listen_addr: ":443"
  tls_cert: "/path/to/cert.crt"
  tls_key: "/path/to/key.key"
```

#### TUN Interface
```yaml
tun:
  name: "tun0"
  address: "10.0.0.1/24"
  mtu: 1500
  dns:
    - "8.8.8.8"
    - "1.1.1.1"
```

#### Upstream Proxy
```yaml
proxy:
  type: "socks5"
  address: "proxy-server:1080"
  username: "user"      # optional
  password: "pass"      # optional
  timeout: 30
```

#### Database
```yaml
database:
  type: "sqlite"  # or "postgres"
  path: "/data/vpn.db"
```

#### Web UI
```yaml
web:
  listen: ":8080"
  admin_username: "admin"
  admin_password: "CHANGE_THIS"
  jwt_secret: "CHANGE_THIS_SECRET"
```

## Usage

### Managing Users

#### Via Web UI
1. Login to `http://localhost:8080`
2. Navigate to "Users" tab
3. Click "Add User"
4. Fill in details:
   - Username & password
   - Email (optional)
   - Traffic limit (GB, 0 = unlimited)
   - Expiration date (optional)

#### Via API
```bash
# Create user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "user1",
    "password": "password123",
    "email": "user1@example.com",
    "traffic_limit": 10737418240,
    "expires_at": "2024-12-31T23:59:59Z"
  }'

# List users
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"

# Get user stats
curl http://localhost:8080/api/v1/users/1/stats \
  -H "Authorization: Bearer $TOKEN"
```

### Client Configuration

Clients connect using the Hysteria2 protocol. Example client config:

```yaml
server: your-server:443

auth: "username:password"

tls:
  sni: your-domain.com
  insecure: false  # Set true for self-signed certs

bandwidth:
  up: 100 mbps
  down: 100 mbps

socks5:
  listen: 127.0.0.1:1080

http:
  listen: 127.0.0.1:8080
```

## API Reference

### Authentication
```
POST /api/v1/auth/login
GET  /api/v1/auth/me
POST /api/v1/auth/logout
```

### Users
```
GET    /api/v1/users
GET    /api/v1/users/:id
POST   /api/v1/users
PUT    /api/v1/users/:id
DELETE /api/v1/users/:id
GET    /api/v1/users/:id/stats
POST   /api/v1/users/:id/reset-traffic
POST   /api/v1/users/:id/disconnect
```

### Statistics
```
GET /api/v1/stats/overview
GET /api/v1/stats/traffic
GET /api/v1/stats/users
```

### Logs
```
GET /api/v1/logs/traffic
GET /api/v1/logs/sessions
```

### System
```
GET /api/v1/system/status
GET /api/v1/system/health
```

## Development

### Build from Source

```bash
# Install dependencies
make deps

# Build binary
make build

# Run locally (requires root for TUN)
sudo make run

# Run tests
make test

# Run linters
make lint
```

### Project Structure

```
vpn-tun-proxy/
├── cmd/vpn-tun-proxy/      # Main application entry point
├── internal/
│   ├── api/                # REST API server
│   ├── config/             # Configuration management
│   ├── database/           # Database layer
│   ├── hysteria/           # Hysteria2 integration
│   ├── logger/             # Logging system
│   ├── orchestrator/       # Component coordinator
│   ├── proxy/              # SOCKS5 client
│   └── tun/                # TUN device management
├── web/                    # Web UI
├── configs/                # Configuration files
├── scripts/                # Helper scripts
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## Deployment

### Docker Compose (Recommended)

```bash
docker-compose up -d
```

### Docker Run

```bash
docker build -t vpn-tun-proxy .

docker run -d \
  --name vpn-tun-proxy \
  --cap-add NET_ADMIN \
  --device /dev/net/tun \
  -p 443:443/udp \
  -p 8080:8080/tcp \
  -v $(pwd)/configs:/etc/vpn-tun-proxy \
  -v $(pwd)/data:/data \
  vpn-tun-proxy
```

### Kubernetes

See `docs/kubernetes.yaml` for example Kubernetes deployment.

## Monitoring

### Health Check

```bash
curl http://localhost:8080/health
```

### Metrics

The application logs to:
- Main log: `/var/log/vpn-tun-proxy.log`
- Traffic log: `/var/log/vpn-tun-proxy-traffic.log`

### Prometheus (Optional)

Add Prometheus metrics by implementing the `/metrics` endpoint.

## Troubleshooting

### TUN device creation fails

```bash
# Check if TUN module is loaded
lsmod | grep tun

# Load TUN module
sudo modprobe tun

# Verify /dev/net/tun exists
ls -l /dev/net/tun
```

### Docker: Cannot create TUN device

Ensure container has proper capabilities:
```yaml
cap_add:
  - NET_ADMIN
devices:
  - /dev/net/tun:/dev/net/tun
```

### Connection issues

1. Check Hysteria2 server is listening:
```bash
docker logs vpn-tun-proxy | grep "Hysteria2 server started"
```

2. Verify upstream proxy is reachable:
```bash
docker exec vpn-tun-proxy nc -zv proxy-server 1080
```

3. Check firewall rules:
```bash
sudo iptables -L -n -v
```

### Database issues

Reset database:
```bash
docker-compose down
rm data/vpn.db
docker-compose up -d
```

## Performance Tuning

### Increase file descriptors

```bash
# In docker-compose.yml
ulimits:
  nofile:
    soft: 65536
    hard: 65536
```

### Optimize bandwidth

Edit `hysteria.bandwidth` in config:
```yaml
hysteria:
  bandwidth:
    up: "500 mbps"
    down: "500 mbps"
```

## Security Considerations

1. **Change default passwords** in `config.yaml`
2. **Use strong JWT secret** for API authentication
3. **Use proper TLS certificates** (not self-signed in production)
4. **Firewall rules** to restrict access
5. **Regular updates** of dependencies
6. **Monitor logs** for suspicious activity

## Contributing

1. Fork the repository
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.

## Acknowledgments

- [Hysteria2](https://github.com/apernet/hysteria) - Fast proxy protocol
- [water](https://github.com/songgao/water) - TUN/TAP library
- [Fiber](https://github.com/gofiber/fiber) - Web framework
- [GORM](https://gorm.io/) - ORM library

## Support

For issues and questions:
- GitHub Issues: [Create an issue](https://github.com/yourusername/vpn-tun-proxy/issues)
- Documentation: See `docs/` directory

## Roadmap

- [ ] IPv6 support
- [ ] Multiple upstream proxy support (load balancing)
- [ ] Traffic shaping and QoS
- [ ] GeoIP-based routing
- [ ] Prometheus metrics
- [ ] Grafana dashboards
- [ ] UDP proxying improvements
- [ ] WebSocket transport
- [ ] Multi-server clustering

---

Made with ❤️ using Go

# vpn-tun-proxy
# vpn-tun-proxy
