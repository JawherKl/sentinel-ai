.PHONY: build test lint docker-build docker-run docker-push

# Build
build:
	@echo "Building Sentinel AI..."
	go build -o bin/sentinel-ai ./cmd/server

# Test
test:
	@echo "Running tests..."
	go test -v -race ./...

# Lint
lint:
	@echo "Running linter..."
	golangci-lint run

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t sentinel-ai:latest .

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 \
		-e OPENROUTER_API_KEY=${OPENROUTER_API_KEY} \
		-e OPENROUTER_MODEL=deepseek \
		sentinel-ai:latest

# Docker compose
docker-compose-up:
	@echo "Starting with Docker Compose..."
	docker-compose up --build

# Clean
clean:
	@echo "Cleaning..."
	go clean
	rm -rf bin/ coverage.html

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run with hot reload (install air: go install github.com/air-verse/air@latest)
dev:
	@echo "Starting development server..."
	air

# Help
help:
	@echo "Available commands:"
	@echo "  make build        - Build binary"
	@echo "  make test         - Run tests"
	@echo "  make lint         - Run linter"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container"
	@echo "  make docker-compose-up - Start with Docker Compose"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make deps         - Install dependencies"
	@echo "  make dev          - Start development server with hot reload"