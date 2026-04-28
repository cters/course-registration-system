# syntax=docker/dockerfile:1.7
FROM golang:1.26-bookworm AS builder
WORKDIR /app

ENV GOPROXY=https://proxy.golang.org,direct
ENV GOSUMDB=off

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o main cmd/server/main.go

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="course-service" \
      org.opencontainers.image.source="https://gitlab.com/dacn9315724/course-registration-ddd"

COPY --from=builder /app/main /app/main

EXPOSE 9092
EXPOSE 50052

ENTRYPOINT ["/app/main"]
