# syntax=docker/dockerfile:1.7
FROM golang:1.26-bookworm AS builder
WORKDIR /app

ENV GOPROXY=direct
ENV GOSUMDB=off

COPY go.mod go.sum vendor ./
RUN go mod verify

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -mod=vendor \
    -ldflags="-s -w" \
    -o main cmd/server/main.go

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="course-service" \
      org.opencontainers.image.source="https://gitlab.com/dacn9315724/course-registration-ddd"

COPY --from=builder /app/main /app/main

EXPOSE 9092
EXPOSE 50052

ENTRYPOINT ["/app/main"]
