.PHONY: build test lint docker-build docker-run clean help

APP_NAME ?= microservice
DOCKER_TAG ?= latest

## build: Compile the Go binary
build:
	@echo "Building $(APP_NAME)..."
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/$(APP_NAME) .

## test: Run tests with race detection and coverage
test:
	@echo "Running tests..."
	go test ./... -v -race -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	golangci-lint run --timeout=5m

## docker-build: Build the Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(DOCKER_TAG) .

## docker-run: Run the application with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker compose up --build -d

## clean: Remove build artifacts and stop containers
clean:
	@echo "Cleaning up..."
	rm -rf bin/ coverage.out
	docker compose down -v --remove-orphans 2>/dev/null || true

## help: Show this help message
help:
	@echo "Available targets:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':'
