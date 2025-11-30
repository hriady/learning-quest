# Environment selection
ENV ?= local
CONFIG_FILE = ./config-$(ENV).yaml
MIGRATIONS_DIR = ./migrations

# Database configuration (for direct migrate CLI usage)
DB_HOST ?= localhost
DB_PORT ?= 5433
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= url_shortener
DB_SSL_MODE ?= disable

DATABASE_URL = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)
MIGRATE = migrate

# Colors for output
GREEN  := \033[0;32m
YELLOW := \033[0;33m
CYAN   := \033[0;36m
NC     := \033[0m

# Detect OS
ifeq ($(OS),Windows_NT)
    DETECTED_OS := Windows
else
    DETECTED_OS := $(shell uname -s)
endif

.PHONY: help
help: ## Show this help message
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) help-windows
else
	@$(MAKE) help-unix
endif

.PHONY: help-unix
help-unix:
	@echo '$(CYAN)Usage: make [target] [ENV=local|development|staging|production]$(NC)'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-25s$(NC) %s\n", $$1, $$2}'
	@echo ''
	@echo 'Examples:'
	@echo '  make setup                    # Initial project setup'
	@echo '  make migrate-up               # Run migrations (local)'
	@echo '  make migrate-up ENV=staging   # Run migrations (staging)'
	@echo '  make migrate-create NAME=add_users'
	@echo '  make dev                      # Start development server'

.PHONY: help-windows
help-windows:
	@echo Usage: make [target] [ENV=local^|development^|staging^|production]
	@echo.
	@echo Available targets:
	@echo   setup                     - Initial project setup
	@echo   migrate-install           - Install golang-migrate CLI tool
	@echo   migrate-up                - Run all pending migrations
	@echo   migrate-down              - Rollback the last migration
	@echo   migrate-down-all          - Rollback all migrations (WARNING)
	@echo   migrate-create            - Create a new migration (NAME=xxx)
	@echo   migrate-version           - Show current migration version
	@echo   migrate-force             - Force migration version (VERSION=x)
	@echo   migrate-goto              - Migrate to specific version (VERSION=x)
	@echo   db-reset                  - Reset database
	@echo   db-seed                   - Run database seed scripts
	@echo   dev                       - Start development server
	@echo   dev-staging               - Start with staging config locally
	@echo   build                     - Build the application binary
	@echo   test                      - Run tests
	@echo   docker-up                 - Start PostgreSQL with Docker Compose
	@echo   docker-down               - Stop PostgreSQL container
	@echo   docker-logs               - Show PostgreSQL logs
	@echo   clean                     - Clean build artifacts
	@echo.
	@echo Examples:
	@echo   make setup
	@echo   make migrate-up
	@echo   make migrate-up ENV=staging
	@echo   make migrate-create NAME=add_users
	@echo   make dev

.PHONY: migrate-install
migrate-install: ## Install golang-migrate CLI tool
	@echo "$(CYAN)Installing golang-migrate...$(NC)"
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "$(GREEN)✓$(NC) golang-migrate installed"

.PHONY: migrate-up
migrate-up: ## Run all pending migrations (ENV=local|development|staging|production)
	@echo "$(CYAN)Running migrations for $(YELLOW)$(ENV)$(CYAN) environment...$(NC)"
	@go run scripts/migrate/main.go -action=up -config=$(CONFIG_FILE)

.PHONY: migrate-down
migrate-down: ## Rollback the last migration
	@echo "$(CYAN)Rolling back migration for $(YELLOW)$(ENV)$(CYAN) environment...$(NC)"
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=down -config=$(CONFIG_FILE) -steps=1

.PHONY: migrate-down-all
migrate-down-all: ## Rollback all migrations (WARNING: destructive)
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) migrate-down-all-windows
else
	@$(MAKE) migrate-down-all-unix
endif

.PHONY: migrate-down-all-unix
migrate-down-all-unix:
	@echo "$(YELLOW)⚠ WARNING: This will rollback ALL migrations for $(ENV) environment!$(NC)"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		APP_ENV=$(ENV) go run scripts/migrate/main.go -action=down -config=$(CONFIG_FILE) -steps=999; \
	fi

.PHONY: migrate-down-all-windows
migrate-down-all-windows:
	@echo WARNING: This will rollback ALL migrations for $(ENV) environment!
	@set /p CONFIRM="Are you sure? [y/N] "
	@if /i "$(CONFIRM)"=="y" APP_ENV=$(ENV) go run scripts/migrate/main.go -action=down -config=$(CONFIG_FILE) -steps=999

.PHONY: migrate-create
migrate-create: ## Create a new migration (usage: make migrate-create NAME=create_users_table)
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) migrate-create-windows
else
	@$(MAKE) migrate-create-unix
endif

.PHONY: migrate-create-unix
migrate-create-unix:
	@if [ -z "$(NAME)" ]; then \
		echo "$(YELLOW)Error:$(NC) NAME is required"; \
		echo "Usage: make migrate-create NAME=create_users_table"; \
		exit 1; \
	fi
	@echo "$(CYAN)Creating new migration: $(NAME)...$(NC)"
	@$(MIGRATE) create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)
	@echo "$(GREEN)✓$(NC) Migration files created in $(MIGRATIONS_DIR)/"

.PHONY: migrate-create-windows
migrate-create-windows:
	@if "$(NAME)"=="" ( \
		echo Error: NAME is required && \
		echo Usage: make migrate-create NAME=create_users_table && \
		exit /b 1 \
	)
	@echo Creating new migration: $(NAME)...
	@$(MIGRATE) create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)
	@echo Migration files created in $(MIGRATIONS_DIR)/

.PHONY: migrate-version
migrate-version: ## Show current migration version
	@echo "$(CYAN)Checking migration version for $(YELLOW)$(ENV)$(CYAN) environment...$(NC)"
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=version -config=$(CONFIG_FILE)

.PHONY: migrate-force
migrate-force: ## Force migration version (usage: make migrate-force VERSION=1)
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) migrate-force-windows
else
	@$(MAKE) migrate-force-unix
endif

.PHONY: migrate-force-unix
migrate-force-unix:
	@if [ -z "$(VERSION)" ]; then \
		echo "$(YELLOW)Error:$(NC) VERSION is required"; \
		echo "Usage: make migrate-force VERSION=1"; \
		exit 1; \
	fi
	@echo "$(YELLOW)⚠ Forcing migration version to $(VERSION) for $(ENV) environment...$(NC)"
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=force -config=$(CONFIG_FILE) -version=$(VERSION)

.PHONY: migrate-force-windows
migrate-force-windows:
	@if "$(VERSION)"=="" ( \
		echo Error: VERSION is required && \
		echo Usage: make migrate-force VERSION=1 && \
		exit /b 1 \
	)
	@echo Forcing migration version to $(VERSION) for $(ENV) environment...
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=force -config=$(CONFIG_FILE) -version=$(VERSION)

.PHONY: migrate-goto
migrate-goto: ## Migrate to specific version (usage: make migrate-goto VERSION=2)
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) migrate-goto-windows
else
	@$(MAKE) migrate-goto-unix
endif

.PHONY: migrate-goto-unix
migrate-goto-unix:
	@if [ -z "$(VERSION)" ]; then \
		echo "$(YELLOW)Error:$(NC) VERSION is required"; \
		echo "Usage: make migrate-goto VERSION=2"; \
		exit 1; \
	fi
	@echo "$(CYAN)Migrating to version $(VERSION) for $(YELLOW)$(ENV)$(CYAN) environment...$(NC)"
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=goto -config=$(CONFIG_FILE) -version=$(VERSION)

.PHONY: migrate-goto-windows
migrate-goto-windows:
	@if "$(VERSION)"=="" ( \
		echo Error: VERSION is required && \
		echo Usage: make migrate-goto VERSION=2 && \
		exit /b 1 \
	)
	@echo Migrating to version $(VERSION) for $(ENV) environment...
	@APP_ENV=$(ENV) go run scripts/migrate/main.go -action=goto -config=$(CONFIG_FILE) -version=$(VERSION)

.PHONY: db-reset
db-reset: ## Reset database (drop all and re-run migrations)
	@echo "$(YELLOW)⚠ This will reset the $(ENV) database!$(NC)"
	@$(MAKE) migrate-down-all ENV=$(ENV)
	@$(MAKE) migrate-up ENV=$(ENV)
	@echo "$(GREEN)✓$(NC) Database reset complete"

.PHONY: dev
dev: ## Start development server (uses config-local.yaml)
	@echo "$(CYAN)Starting development server...$(NC)"
	@go run cmd/main.go

.PHONY: build
build: ## Build the application binary
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) build-windows
else
	@$(MAKE) build-unix
endif

.PHONY: build-unix
build-unix:
	@echo "$(CYAN)Building application...$(NC)"
	@go build -o bin/app cmd/main.go
	@echo "$(GREEN)✓$(NC) Built binary: bin/app"

.PHONY: build-windows
build-windows:
	@echo Building application...
	@go build -o bin\app.exe cmd/main.go
	@echo Built binary: bin\app.exe

.PHONY: test
test: 
	@echo "$(CYAN)Running tests...$(NC)"
	@go test -v ./...

.PHONY: docker-up
docker-up: ## Start PostgreSQL with Docker Compose
	@echo "$(CYAN)Starting PostgreSQL container...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✓$(NC) PostgreSQL running on localhost:5432"

.PHONY: docker-down
docker-down: ## Stop PostgreSQL container
	@echo "$(CYAN)Stopping PostgreSQL container...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✓$(NC) PostgreSQL stopped"

.PHONY: docker-logs
docker-logs: ## Show PostgreSQL logs
	@docker-compose logs -f postgres

.PHONY: clean
clean: ## Clean build artifacts
ifeq ($(DETECTED_OS),Windows)
	@$(MAKE) clean-windows
else
	@$(MAKE) clean-unix
endif

.PHONY: clean-unix
clean-unix:
	@echo "$(CYAN)Cleaning build artifacts...$(NC)"
	@rm -rf bin/
	@echo "$(GREEN)✓$(NC) Clean complete"

.PHONY: clean-windows
clean-windows:
	@echo Cleaning build artifacts...
	@if exist bin rmdir /S /Q bin
	@echo Clean complete