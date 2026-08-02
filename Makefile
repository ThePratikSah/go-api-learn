# Variables
DB_URL := "sqlite3://go.db"
MIGRATIONS_DIR := "migrations"

.PHONY: help migration migrate-up migrate-down migrate-down-all migrate-version migrate-force run

help: ## Display available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

## ----------------------------------------------------------------------
## MIGRATIONS (Atlas & golang-migrate)
## ----------------------------------------------------------------------

migration: ## Generate a new migration file using Atlas from GORM structs (Usage: make migration name=add_users_table)
ifndef name
	$(error Missing migration name. Usage: make migration name=create_users_table)
endif
	@echo "Generating migration: $(name)..."
	atlas migrate diff $(name) --env gorm

migrate-up: ## Apply all pending database migrations
	@echo "Running up migrations..."
	migrate -database $(DB_URL) -path $(MIGRATIONS_DIR) up

migrate-down: ## Rollback the last applied migration
	@echo "Rolling back 1 migration..."
	migrate -database $(DB_URL) -path $(MIGRATIONS_DIR) down 1

migrate-down-all: ## Rollback ALL migrations
	@echo "Rolling back all migrations..."
	migrate -database $(DB_URL) -path $(MIGRATIONS_DIR) down -all

migrate-version: ## Print current migration version
	migrate -database $(DB_URL) -path $(MIGRATIONS_DIR) version

migrate-force: ## Force set migration version (Usage: make migrate-force version=1)
ifndef version
	$(error Missing version. Usage: make migrate-force version=1)
endif
	migrate -database $(DB_URL) -path $(MIGRATIONS_DIR) force $(version)

## ----------------------------------------------------------------------
## APP COMMANDS
## ----------------------------------------------------------------------

run: ## Run the Go server
	go run cmd/main.go
