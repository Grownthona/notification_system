.PHONY: help build test lint run docker-up docker-down migrate-up migrate-down clean

# Variables
APP_NAME=notification-system
SERVER_BIN=bin/server
WORKER_BIN=bin/worker
DOCKER_COMPOSE=docker-compose

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application binaries
	@echo "Building server..."
	@go build -o $(SERVER_BIN) ./cmd/server
	@echo "Building worker..."
	@go build -o $(WORKER_BIN) ./cmd/worker
	@echo "Build complete!"

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	@echo "Tests complete!"

test-coverage: test ## Run tests with coverage report
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linters
	@echo "Running linters..."
	@golangci-lint run ./...
	@echo "Linting complete!"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Formatting complete!"

run-server: ## Run the server locally
	@echo "Starting server..."
	@go run ./cmd/server/main.go

run-worker: ## Run the worker locally
	@echo "Starting worker..."
	@go run ./cmd/worker/main.go

docker-build: ## Build Docker images
	@echo "Building Docker images..."
	@$(DOCKER_COMPOSE) build
	@echo "Docker images built!"

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@$(DOCKER_COMPOSE) up -d
	@echo "Containers started!"
	@echo "API: http://localhost:8080"
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3000 (admin/admin)"

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@$(DOCKER_COMPOSE) down
	@echo "Containers stopped!"

docker-logs: ## View Docker container logs
	@$(DOCKER_COMPOSE) logs -f

migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	@mysql -h localhost -u root -p$(DB_PASSWORD) notifications < scripts/migrations/000001_create_notification_table.up.sql
	@echo "Migrations complete!"

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	@mysql -h localhost -u root -p$(DB_PASSWORD) notifications < scripts/migrations/000001_create_notification_table.down.sql
	@echo "Rollback complete!"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.txt coverage.html
	@echo "Clean complete!"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded!"

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed!"

.DEFAULT_GOAL := help
