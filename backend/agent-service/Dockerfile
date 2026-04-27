# syntax=docker/dockerfile:1.7
# Build context must be the repo root so the local agent/ module is accessible.
# docker-compose sets: context: . dockerfile: backend/agent-service/Dockerfile
FROM golang:1.26-bookworm AS builder

WORKDIR /app
ENV GOPROXY=direct
ENV GOSUMDB=off

# Copy local agent module first (satisfies replace directive: ../../agent)
COPY agent/ ./agent/

# Copy module files before source for layer caching
COPY backend/agent-service/go.mod backend/agent-service/go.sum ./backend/agent-service/
WORKDIR /app/backend/agent-service
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy remaining source
WORKDIR /app
COPY backend/agent-service/ ./backend/agent-service/

WORKDIR /app/backend/agent-service
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /app/main ./cmd/server/main.go

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="agent-service" \
      org.opencontainers.image.source="https://gitlab.com/dacn9315724/course-registration-ddd"

COPY --from=builder /app/main /app/main

EXPOSE 9095

ENTRYPOINT ["/app/main"]
