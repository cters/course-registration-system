FROM golang:1.25-alpine AS builder

RUN wget -O /goose https://github.com/pressly/goose/releases/download/v3.26.0/goose_linux_x86_64
RUN chmod +x /goose

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /goose /bin/goose
COPY auth-service/internal/auth/infrastructure/persistence/schema /migrations/auth
COPY course-service/internal/course/infrastructure/persistence/schema /migrations/course
COPY decision-service/internal/decision/infrastructure/persistence/decision/schema /migrations/decision
COPY registration-service/internal/registration/infrastructure/persistence/schema /migrations/registration
WORKDIR /migrations