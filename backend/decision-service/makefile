include .env

GOOSE_DBSTRING ?= "postgresql://$(strip $(DB_USER)):$(strip $(DB_PASSWORD))@$(strip $(DB_HOST)):$(strip $(DB_PORT))/$(strip $(DB_NAME))?sslmode=$(strip $(DB_SSL))"
GOOSE_MIGRATION_DIR ?= internal/decision/infrastructure/persistence/decision/schema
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

# Test commands
test:
	@echo "Running all tests..."
	go test ./internal/decision/... -v -count=1

test-service:
	@echo "Running application service tests..."
	go test ./internal/decision/application/service/... -v -count=1

test-handler:
	@echo "Running HTTP handler tests..."
	go test ./internal/decision/controller/http/... -v -count=1

test-coverage:
	@echo "Running tests with coverage..."
	go test ./internal/decision/... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-short:
	@echo "Running tests (short mode)..."
	go test ./internal/decision/... -short -count=1

test-clean:
	@echo "Cleaning test cache and coverage files..."
	go clean -testcache
	rm -f coverage.out coverage.html

# gRPC proto generation
proto:
	@echo "Generating gRPC code from proto files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		internal/decision/proto/*.proto
	@echo "Proto files generated successfully"

test-grpc:
	@echo "Running gRPC tests..."
	go test ./internal/decision/controller/grpc/... -v -count=1

.PHONY: dev create_migration upse downse sqlgen swag test test-service test-handler test-coverage test-short test-clean proto test-grpc