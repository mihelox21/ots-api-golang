.PHONY: help build run clean test fmt vet lint install-deps dev

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Binary name
BINARY_NAME=api
BINARY_PATH=bin/$(BINARY_NAME)
MAIN_PATH=cmd/api/main.go

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

install-deps: ## Install Go dependencies
	$(GOGET) -u github.com/gofiber/fiber/v3
	$(GOGET) -u github.com/jmoiron/sqlx
	$(GOGET) -u github.com/go-sql-driver/mysql
	$(GOGET) -u github.com/joho/godotenv
	$(GOMOD) tidy

build: ## Build the application
	@echo "Building..."
	@mkdir -p bin
	$(GOBUILD) -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_PATH)"

run: ## Run the application
	$(GORUN) $(MAIN_PATH)

stop: ## Stop the running application
	@echo "Stopping API server..."; \
	PID=$$(lsof -ti:3000 2>/dev/null || echo ""); \
	if [ -n "$$PID" ]; then \
		kill $$PID 2>/dev/null && echo "API server stopped (PID: $$PID)" || echo "Failed to stop server"; \
	else \
		echo "No running instance found on port 3000"; \
	fi

dev: ## Run with auto-reload (requires air)
	@which air > /dev/null || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	air

clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -rf bin/
	rm -rf tmp/

test: ## Run tests
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

fmt: ## Format Go code
	$(GOFMT) ./...

vet: ## Run go vet
	$(GOVET) ./...

lint: ## Run golangci-lint
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

tidy: ## Tidy and verify dependencies
	$(GOMOD) tidy
	$(GOMOD) verify

check: fmt vet ## Run all checks (fmt, vet)

start: build ## Build and run the application
	./$(BINARY_PATH)

setup: ## Initial project setup
	@echo "Setting up project..."
	@cp -n .env.example .env 2>/dev/null || echo ".env already exists"
	@echo "Please edit .env with your configuration"
	@make install-deps
	@echo "Setup complete!"

docker-build: ## Build Docker image
	docker build -t ots74-api:latest .

docker-run: ## Run Docker container
	docker run -p 3000:3000 --env-file .env ots74-api:latest

.DEFAULT_GOAL := help


