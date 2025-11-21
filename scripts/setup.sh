#!/bin/bash

# VPN TUN Proxy - Setup Script

set -e

echo "=== VPN TUN Proxy Setup ==="
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo "Please run as root (required for TUN device)"
    exit 1
fi

# Create directories
echo "Creating directories..."
mkdir -p configs/certs
mkdir -p data
mkdir -p logs
mkdir -p web/static/{css,js}

# Copy example config if not exists
if [ ! -f configs/config.yaml ]; then
    echo "Creating configuration file..."
    cp configs/config.yaml.example configs/config.yaml
    echo "✓ Configuration file created at configs/config.yaml"
    echo "  Please edit it with your settings!"
else
    echo "✓ Configuration file already exists"
fi

# Generate self-signed certificates
if [ ! -f configs/certs/server.crt ]; then
    echo "Generating self-signed TLS certificates..."
    openssl req -x509 -newkey rsa:4096 \
        -keyout configs/certs/server.key \
        -out configs/certs/server.crt \
        -days 365 -nodes \
        -subj "/C=US/ST=State/L=City/O=VPN/CN=vpn-server"
    chmod 600 configs/certs/server.key
    echo "✓ TLS certificates generated"
else
    echo "✓ TLS certificates already exist"
fi

# Set permissions
echo "Setting permissions..."
chmod 755 configs
chmod 644 configs/config.yaml
chmod 755 data logs

echo ""
echo "=== Setup Complete ==="
echo ""
echo "Next steps:"
echo "1. Edit configs/config.yaml with your settings"
echo "2. Configure your upstream SOCKS5 proxy address"
echo "3. Change admin password and JWT secret"
echo "4. Run: make docker-run"
echo ""

