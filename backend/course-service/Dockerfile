# STEP 1: Build the Go app
FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go run github.com/swaggo/swag/cmd/swag@latest init -g ./cmd/server/main.go -d . -o ./cmd/swag/docs
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main cmd/server/main.go

# STEP 2: Create a minimal image to run the Go app
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /app/main /app/main

# Expose the port the app runs on
EXPOSE 9092
EXPOSE 50052

# Command to run the executable
ENTRYPOINT ["/app/main"]