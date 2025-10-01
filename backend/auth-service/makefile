include .env

GOOSE_DBSTRING ?= "postgresql://$(strip $(DB_USER)):$(strip $(DB_PASSWORD))@$(strip $(DB_HOST)):$(strip $(DB_PORT))/$(strip $(DB_NAME))?sslmode=$(strip $(DB_SSL))"
GOOSE_MIGRATION_DIR ?= internal/auth/infrastructure/persistence/schema 
GOOSE_DRIVER ?= postgres

APP_NAME := server

all: sqlgen upse swag dev

dev: 
	@echo "Starting development server..."
	go run ./cmd/$(APP_NAME)

create_migration:
	@goose -dir=$(GOOSE_MIGRATION_DIR) create $(name) sql

upse:
	goose $(GOOSE_DRIVER) -dir=$(GOOSE_MIGRATION_DIR) $(GOOSE_DBSTRING) up

downse:
	goose $(GOOSE_DRIVER) -dir=$(GOOSE_MIGRATION_DIR) $(GOOSE_DBSTRING) reset

sqlgen:
	sqlc generate

swag:
	@echo "Generating Swagger documentation..."
	swag init -g ./cmd/server/main.go -d . -o ./cmd/swag/docs

.PHONY: dev create_migration upse downse sqlgen swag