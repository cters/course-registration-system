include .env

GOOSE_DBSTRING ?= $(STR_POSTGRESQL)
GOOSE_MIGRATION_DIR ?= internal/course/infrastructure/persistence/schema 
GOOSE_DRIVER ?= postgres

PROTOC := protoc
PROTO_DIR = internal/course/proto
OUT_DIR = internal/course/proto 

APP_NAME := server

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

.PHONY: dev create_migration upse downse sqlgen swag proto