include .env

GOOSE_DBSTRING ?= "postgresql://$(strip $(WRITE_DB_USER)):$(strip $(WRITE_DB_PASSWORD))@$(strip $(WRITE_DB_HOST)):$(strip $(WRITE_DB_PORT))/$(strip $(WRITE_DB_NAME))?sslmode=$(strip $(WRITE_DB_SSL))"
GOOSE_MIGRATION_DIR ?= internal/auth/infrastructure/persistence/schema 
GOOSE_DRIVER ?= postgres

APP_NAME := server

all: sqlgen proto upse swag dev

dev: 
	@echo "Starting development server..."
	go run ./cmd/$(APP_NAME)

build:
	@echo "Building development server..."
	go build -o build/$(APP_NAME) ./cmd/$(APP_NAME)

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

proto:
	@echo "Generating gRPC code..."
	protoc --go_out=internal/auth/proto --go-grpc_out=internal/auth/proto internal/auth/proto/*.proto

test:
	@echo "Running integration tests..."
	go test ./tests/integration -v

.PHONY: dev build create_migration upse downse sqlgen swag proto test