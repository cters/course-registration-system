FROM golang:1.24 AS builder
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY auth-service/internal/auth/infrastructure/persistence/schema /migrations/auth
COPY course-service/internal/course/infrastructure/persistence/schema /migrations/course
COPY registration-service/internal/registration/infrastructure/persistence/schema /migrations/registration
COPY workflow-service/internal/operator/infrastructure/persistence/schema /migrations/operator
WORKDIR /migrations