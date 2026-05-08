<p align="center">
	<img src="frontend/app/favicon.ico" alt="Course Registration System logo" width="80" />
</p>

<h1 align="center">Course Registration System</h1>

<p align="center">
	A microservice-based monorepo for course registration, with high-concurrency enrollment flow,
	policy-driven decisioning, and two Next.js web applications.
</p>

## Overview

This repository contains a full local platform for university course registration:

- Backend microservices in Go (Auth, Course, Registration, Decision)
- API gateway via Nginx
- PostgreSQL per service, Redis + Sentinel, and PgBouncer
- Main student-facing frontend (Next.js)
- Rule management UI for decision/rule editing (Next.js)
- Load testing and synthetic data generation with k6 + faker

> [!NOTE]
> The API gateway exposes backend endpoints at http://localhost:8081/v1/api.

## Architecture
<p align="center">
	<img src="docs/architecture.png" alt="System Architecture">
</p>

## Monorepo Map

| Path | Purpose |
|---|---|
| backend/auth-service | Authentication and student identity APIs |
| backend/course-service | Course, class, subject data APIs |
| backend/registration-service | Enrollment workflow, concurrency control, SSE |
| backend/decision-service | Policy/rule evaluation service |
| frontend | Main student-facing web app |
| rule-management-ui | Rule authoring and decision management UI |
| loadtesting | k6 scenarios, faker data generation, seeding helpers |
| docs | Architecture and rule design notes |

## Service Matrix

| Service | HTTP | gRPC | Main role |
|---|---:|---:|---|
| auth-service | 9091 | 50051 | Authentication, user/student identity |
| course-service | 9092 | 50052 | Course catalog, classes, schedule data |
| registration-service | 9093 | 50053 | Registration orchestration and enrollment pipeline |
| decision-service | 9094 | 50054 | Business rules and decisioning |
| nginx (gateway) | 8081 | - | Unified API entrypoint |

## Prerequisites

- Docker + Docker Compose v2
- GNU Make
- Bash
- Node.js 20+ and pnpm (for frontend apps)
- Go 1.25+ (only if running services outside Docker)

## Quick Start (Local, Docker First)

1. Create service environment files.

```bash
cp backend/auth-service/.env.example backend/auth-service/.env
cp backend/course-service/.env.example backend/course-service/.env
cp backend/registration-service/.env.example backend/registration-service/.env
cp backend/decision-service/.env.example backend/decision-service/.env
cp frontend/.env.example frontend/.env.local
cp rule-management-ui/.env.example rule-management-ui/.env
```

2. Add the following line to /etc/hosts to resolve all hosts to 127.0.0.1:
```bash
127.0.0.1       localhost redis redis-sentinel postgres-auth postgres-course postgres-registration postgres-decision pgbouncer postgres auth-service course-service registration-service decision-service agent-service
```

3. Build and start infrastructure + backend services.

```bash
make docker-build
make docker-up
```

4. (Recommended) Generate and seed local test data, then warm caches.

```bash
bash ./loadtesting/k6/tests.sh generate
bash ./loadtesting/k6/tests.sh seed
bash ./loadtesting/k6/tests.sh warmup
```

5. Confirm the gateway is reachable.

```bash
curl -i http://localhost:8081/v1/api/period
```

6. Follow logs when needed.

```bash
make docker-logs
```

> [!WARNING]
> The root Makefile defaults K6_LOCAL_SCRIPT to ./loadtesting/k6/tests.local.sh. In this repository, the available script is ./loadtesting/k6/tests.sh. Use direct bash commands above, or override the variable when using make:
>
> make K6_LOCAL_SCRIPT=./loadtesting/k6/tests.sh generate

## Run Web Apps

### Frontend (student app)

```bash
cd frontend
pnpm install
pnpm dev
```

Open http://localhost:3000

### Rule Management UI

```bash
cd rule-management-ui
npm install
npm run dev -- -p 3001
```

Open http://localhost:3001

## Developer Workflows

### Run a single backend service locally (without Docker image build)

Example for Auth Service:

```bash
cd backend/auth-service
cp .env.example .env
make dev
```

The other backend services follow the same pattern in their own folders.

### Run database migrations for all services

If you are running the backend services locally without Docker, or need to run migrations manually, you can use a single command to execute migrations across all backend services:

```bash
make migrate-all
```

This avoids the need to `cd` into each service folder. Under the hood, it runs `make upse` for auth, course, and registration services, and `make upse-all` for the decision service.

### Useful root commands

```bash
make docker-down
make docker-logs
make refresh-mv
make migrate-all
```

### Registration SSE endpoint

The Nginx config routes server-sent events through:

- http://localhost:8081/v1/api/registration/events

## Load Testing

Run the end-to-end load flow:

```bash
bash ./loadtesting/k6/tests.sh all
```

Run only k6 test phase:

```bash
bash ./loadtesting/k6/tests.sh test
```

Shard contention scenario:

```bash
bash ./loadtesting/k6/tests.sh test-shard
```

## Documentation Index

- Architecture and optimization notes: docs/optimize.md
- Rule inventory: docs/inventory_rules.md
- DMN examples: docs/dmn.md
- Rule service design notes: docs/zen.md
- Data schema reference: docs/database_schema.json

## Troubleshooting

> [!TIP]
> If API calls fail from frontends, verify that backend services are reachable through the gateway at port 8081, and that frontend env files point to the correct base URL.

Common checks:

```bash
docker compose ps
docker compose logs -f nginx
docker compose logs -f auth-service course-service registration-service decision-service
```

If you need to reset generated data and caches:

```bash
bash ./loadtesting/k6/tests.sh clean
bash ./loadtesting/k6/tests.sh generate
bash ./loadtesting/k6/tests.sh seed
bash ./loadtesting/k6/tests.sh warmup
```
