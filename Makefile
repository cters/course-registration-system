SHELL := /usr/bin/env bash

DOCKER_COMPOSE ?= docker compose
COMPOSE_FILE ?= docker-compose.yml
K6_LOCAL_SCRIPT ?= ./loadtesting/k6/tests.local.sh

.PHONY: help docker-build docker-up docker-down docker-logs generate seed refresh-mv warmup bootstrap

help:
	@echo "Available commands:"
	@echo "  make docker-build   - Build all services from docker-compose"
	@echo "  make docker-up      - Start docker-compose in detached mode"
	@echo "  make docker-down    - Stop and remove docker-compose services"
	@echo "  make docker-logs    - Tail docker-compose logs"
	@echo "  make generate       - Generate faker data (local mode)"
	@echo "  make seed           - Seed data into databases (local mode)"
	@echo "  make refresh-mv     - Refresh materialized views in auth/course DB"
	@echo "  make warmup         - Warmup caches (includes API warmup flow)"
	@echo "  make bootstrap      - Run full flow: build -> up -> generate -> seed -> warmup"
	@echo "  make migrate-all    - Run database migrations for all backend services"

docker-build:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) build

docker-up:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d

docker-down:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down

docker-logs:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) logs -f

generate:
	bash $(K6_LOCAL_SCRIPT) generate

seed:
	bash $(K6_LOCAL_SCRIPT) seed

refresh-mv:
	docker exec postgres_auth psql -U auth_user -d auth_db -c "REFRESH MATERIALIZED VIEW mv_user_rule_facts;"
	docker exec postgres_course psql -U course_user -d course_db -c "REFRESH MATERIALIZED VIEW mv_subject_rule_facts;"

warmup:
	bash $(K6_LOCAL_SCRIPT) warmup

bootstrap: docker-build docker-up generate seed warmup

migrate-all:
	make -C backend/auth-service upse
	make -C backend/course-service upse
	make -C backend/registration-service upse
	make -C backend/decision-service upse-all
