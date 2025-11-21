# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    make \
    gcc \
    musl-dev \
    linux-headers \
    iptables \
    iproute2

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev') -X main.BuildTime=$(date -u '+%Y-%m-%d_%H:%M:%S')" \
    -o /app/bin/vpn-tun-proxy \
    ./cmd/vpn-tun-proxy

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    iptables \
    iproute2 \
    tzdata

# Create necessary directories
RUN mkdir -p /etc/vpn-tun-proxy /data /var/log /var/www

# Copy binary from builder
COPY --from=builder /app/bin/vpn-tun-proxy /usr/local/bin/vpn-tun-proxy

# Copy web UI
COPY web/ /var/www/

# Set working directory
WORKDIR /app

# Expose ports
# 443/udp for Hysteria2
# 8080/tcp for Web UI
EXPOSE 443/udp 8080/tcp

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run as root (required for TUN device management)
# In production, consider using capabilities instead
USER root

# Entry point
ENTRYPOINT ["/usr/local/bin/vpn-tun-proxy"]
CMD ["--config", "/etc/vpn-tun-proxy/config.yaml"]

