APP_NAME := server

all: build

dev:
	@echo "Starting agent-service..."
	go run ./cmd/$(APP_NAME)

build:
	CGO_ENABLED=0 go build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

test:
	go test ./internal/... -v -count=1

test-coverage:
	go test ./internal/... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-short:
	go test ./internal/... -short -count=1

test-clean:
	go clean -testcache
	rm -f coverage.out coverage.html

vet:
	go vet ./...

.PHONY: all dev build test test-coverage test-short test-clean vet
