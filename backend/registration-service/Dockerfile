# STEP 1: Build the Go app
FROM golang:1.25 AS builder
WORKDIR /app

RUN apt-get update && apt-get install -y protobuf-compiler
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN protoc --go_out=internal/registration/proto --go-grpc_out=internal/registration/proto internal/registration/proto/*.proto
RUN go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate
RUN go run github.com/swaggo/swag/cmd/swag@latest init -g ./cmd/server/main.go -d . -o ./cmd/swag/docs
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -linkmode 'external' -extldflags '-static'" \
    -o main cmd/server/main.go

# STEP 2: Create a minimal image to run the Go app
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /app/main /app/main

# Expose the port the app runs on
EXPOSE 9093
EXPOSE 50053

# Command to run the executable
ENTRYPOINT ["/app/main"]