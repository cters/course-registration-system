# syntax=docker/dockerfile:1.7
FROM golang:1.23-alpine3.20 AS builder
RUN apk add --no-cache git
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/pressly/goose/v3/cmd/goose@v3.22.0

FROM alpine:3.20
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY schema /migrations
WORKDIR /migrations