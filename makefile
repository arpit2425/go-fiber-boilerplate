# ------------------------------
# App configuration
# ------------------------------
APP_NAME := myapp
CMD_DIR  := cmd/server
MAIN     := $(CMD_DIR)/main.go
BIN_DIR  := bin
BIN      := $(BIN_DIR)/$(APP_NAME)

GO       := go
GOFLAGS  := -v
ENV_FILE := .env

# ------------------------------
# Default target
# ------------------------------
.DEFAULT_GOAL := help

# ------------------------------
# Colors
# ------------------------------
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m

# ------------------------------
# Help
# ------------------------------
help: ## Show available commands
	@echo "$(GREEN)Available commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
	| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ------------------------------
# Development
# ------------------------------
run: ## Run app locally (.env loaded)
	@echo "$(GREEN)Running application...$(NC)"
	@export $$(grep -v '^#' $(ENV_FILE) | xargs) && \
	$(GO) run $(MAIN)

dev: run ## Alias for run

watch: ## Run with hot reload (requires air)
	@air

# ------------------------------
# Build
# ------------------------------
build: ## Build binary
	@echo "$(GREEN)Building binary...$(NC)"
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN) $(MAIN)

build-linux: ## Build Linux binary
	GOOS=linux GOARCH=amd64 $(GO) build -o $(BIN) $(MAIN)

# ------------------------------
# Test
# ------------------------------
test: ## Run all tests
	$(GO) test ./...

test-cover: ## Run tests with coverage
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out

race: ## Run race detector
	$(GO) test -race ./...

# ------------------------------
# Code quality
# ------------------------------
fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

lint: ## Run golangci-lint
	golangci-lint run

check: fmt vet test ## Run basic checks

# ------------------------------
# Dependency management
# ------------------------------
deps: ## Download dependencies
	$(GO) mod tidy
	$(GO) mod download

upgrade: ## Upgrade dependencies
	$(GO) get -u ./...
	$(GO) mod tidy

# ------------------------------
# Docker
# ------------------------------
docker-build: ## Build docker image
	docker build -t $(APP_NAME):latest .

docker-run: ## Run docker container
	docker run --rm -p 8080:8080 --env-file .env $(APP_NAME):latest

docker-stop: ## Stop running containers
	docker ps -q --filter "ancestor=$(APP_NAME)" | xargs -r docker stop

# ------------------------------
# Cleanup
# ------------------------------
clean: ## Clean build artifacts
	rm -rf $(BIN_DIR) coverage.out

# ------------------------------
# Tooling
# ------------------------------
install-air: ## Install air for hot reload
	go install github.com/cosmtrek/air@latest

install-lint: ## Install golangci-lint
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
