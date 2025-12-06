include .env

# GOOSE_DBSTRING ?= "postgresql://$(strip $(WRITE_DB_USER)):$(strip $(WRITE_DB_PASSWORD))@$(strip $(WRITE_DB_HOST)):$(strip $(WRITE_DB_PORT))/$(strip $(WRITE_DB_NAME))?sslmode=$(strip $(WRITE_DB_SSL))"
GOOSE_DBSTRING ?= "postgresql://$(strip $(DB_USER)):$(strip $(DB_PASSWORD))@$(strip $(DB_HOST)):$(strip $(DB_PORT))/$(strip $(DB_NAME))?sslmode=$(strip $(DB_SSL))"
GOOSE_MIGRATION_DIR ?= internal/course/infrastructure/persistence/schema 
GOOSE_DRIVER ?= postgres

PROTOC := protoc
PROTO_DIR = internal/course/proto
OUT_DIR = internal/course/proto 

APP_NAME := server

all: sqlgen upse proto swag dev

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
	swag init -g cmd/server/main.go -d . -o cmd/swag/docs

proto:
	$(PROTOC) --go_out=$(OUT_DIR) --go-grpc_out=$(OUT_DIR) $(PROTO_DIR)/*.proto

test:
	@echo "Running integration tests..."
	go test ./tests/integration -v

.PHONY: dev create_migration upse downse sqlgen swag proto test