.PHONY: help run build test clean migrate-up migrate-down docker-up docker-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the application
	@go run cmd/api/main.go

build: ## Build the application
	@echo "Building..."
	@go build -o bin/api cmd/api/main.go
	@echo "Build complete!"

test: ## Run tests
	@go test -v ./...

clean: ## Clean build artifacts
	@rm -rf bin/
	@echo "Cleaned!"

deps: ## Download dependencies
	@go mod download
	@go mod tidy

docker-up: ## Start Docker services (PostgreSQL)
	@docker-compose up -d

docker-down: ## Stop Docker services
	@docker-compose down

docker-logs: ## View Docker logs
	@docker-compose logs -f

lint: ## Run linter
	@golangci-lint run

.DEFAULT_GOAL := help
