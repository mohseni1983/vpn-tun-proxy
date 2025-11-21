.PHONY: build run test clean docker docker-run deps lint fmt

# Application name
APP_NAME := vpn-tun-proxy
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Directories
BIN_DIR := bin
CMD_DIR := cmd/$(APP_NAME)

# Build the application
build:
	@echo "Building $(APP_NAME) version $(VERSION)..."
	@mkdir -p $(BIN_DIR)
	go build $(LDFLAGS) -o $(BIN_DIR)/$(APP_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BIN_DIR)/$(APP_NAME)"

# Run locally (requires root for TUN device)
run: build
	@echo "Running $(APP_NAME)..."
	sudo $(BIN_DIR)/$(APP_NAME) --config configs/config.yaml

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Run linters
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@which goimports > /dev/null || (echo "Installing goimports..." && go install golang.org/x/tools/cmd/goimports@latest)
	goimports -w .

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BIN_DIR)
	rm -f coverage.out coverage.html
	go clean

# Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "Docker image built: $(APP_NAME):$(VERSION)"

# Run in Docker
docker-run:
	@echo "Running $(APP_NAME) in Docker..."
	docker-compose up -d
	@echo "Container started. Web UI: http://localhost:8080"

# Stop Docker containers
docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down

# View Docker logs
docker-logs:
	docker-compose logs -f

# Generate TLS certificates (for testing)
gen-certs:
	@echo "Generating self-signed certificates..."
	@mkdir -p configs/certs
	openssl req -x509 -newkey rsa:4096 -keyout configs/certs/server.key \
		-out configs/certs/server.crt -days 365 -nodes \
		-subj "/C=US/ST=State/L=City/O=Org/CN=localhost"
	@echo "Certificates generated in configs/certs/"

# Create example config
init-config:
	@echo "Creating example configuration..."
	@mkdir -p configs data logs
	@if [ ! -f configs/config.yaml ]; then \
		cp configs/config.yaml.example configs/config.yaml; \
		echo "Created configs/config.yaml - please edit with your settings"; \
	else \
		echo "configs/config.yaml already exists"; \
	fi

# Setup development environment
setup: deps init-config gen-certs
	@echo "Development environment setup complete!"
	@echo "Edit configs/config.yaml and run 'make build' to continue"

# Generate Go code (e.g., from protobuf or similar)
generate:
	@echo "Generating Go code..."
	go generate ./...

# Run all checks before commit
check: fmt lint test
	@echo "All checks passed!"

# Show help
help:
	@echo "Available targets:"
	@echo "  build       - Build the application"
	@echo "  run         - Build and run locally (requires root)"
	@echo "  test        - Run tests with coverage"
	@echo "  bench       - Run benchmarks"
	@echo "  deps        - Install dependencies"
	@echo "  lint        - Run linters"
	@echo "  fmt         - Format code"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker      - Build Docker image"
	@echo "  docker-run  - Run in Docker"
	@echo "  docker-stop - Stop Docker containers"
	@echo "  docker-logs - View Docker logs"
	@echo "  gen-certs   - Generate self-signed certificates"
	@echo "  init-config - Create example configuration"
	@echo "  setup       - Setup development environment"
	@echo "  check       - Run all checks (fmt, lint, test)"
	@echo "  help        - Show this help message"

