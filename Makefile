.PHONY: help build run test clean docker-up docker-down migrate lint

# Default target
help:
	@echo "Available targets:"
	@echo "  build        Build the application"
	@echo "  run          Run the application"
	@echo "  test         Run tests"
	@echo "  test-coverage Run tests with coverage"
	@echo "  clean        Clean build artifacts"
	@echo "  docker-up    Start Docker services"
	@echo "  docker-down  Stop Docker services"
	@echo "  migrate      Run database migrations"
	@echo "  lint         Run linter"
	@echo "  fmt          Format code"
	@echo "  deps         Download dependencies"

# Build the application
build:
	@echo "Building billing service..."
	go build -o bin/billing-service ./cmd/server

# Run the application
run:
	@echo "Running billing service..."
	go run ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Start Docker services
docker-up:
	@echo "Starting Docker services..."
	docker-compose up -d

# Stop Docker services
docker-down:
	@echo "Stopping Docker services..."
	docker-compose down

# Build and start everything
docker-build:
	@echo "Building and starting Docker services..."
	docker-compose up -d --build

# Run database migrations
migrate:
	@echo "Running database migrations..."
	migrate -path migrations -database "postgres://billing_user:billing_pass@localhost:5432/billing_db?sslmode=disable" up

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run integration tests (requires running database)
test-integration:
	@echo "Running integration tests..."
	DB_HOST=localhost DB_PORT=5432 go test -v ./test/...

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	swag init -g cmd/server/main.go

# Benchmark tests
benchmark:
	@echo "Running benchmark tests..."
	go test -bench=. -benchmem ./...

# Security scan
security:
	@echo "Running security scan..."
	gosec ./...