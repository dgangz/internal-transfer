.PHONY: help build run test clean docker-up docker-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o main .

run: ## Run the application
	go run main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Clean build artifacts
	rm -f main coverage.out coverage.html

docker-up: ## Start application with Docker Compose
	docker-compose up --build

docker-down: ## Stop Docker Compose services
	docker-compose down

docker-clean: ## Stop and remove all Docker volumes
	docker-compose down -v

deps: ## Download dependencies
	go mod download
	go mod tidy
