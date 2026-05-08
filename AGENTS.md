# AGENTS.md

## Gotchas

- **Backend makefiles are lowercase `makefile`** (not `Makefile`). Use `make -C backend/decision-service test` not `make -C backend/decision-service Makefile test`.
- **Root Makefile references a non-existent script**: `K6_LOCAL_SCRIPT` defaults to `./loadtesting/k6/tests.local.sh`. The real script is `./loadtesting/k6/tests.sh`. Use direct bash commands or override the variable.
- **`/etc/hosts` required**: add `127.0.0.1 localhost redis postgres auth-service course-service registration-service decision-service` or services won't resolve each other.
- **Each backend service needs `.env`**: copy from `.env.example` in each service dir before running outside Docker.
- **`agent/` is a separate Go module** (`go.mod`), consumed by `backend/agent-service` via `replace ../../agent`. The agent module must never import `gin`, `net/http`, or any backend package.
- **Agent-service Docker build context is the repo root** (not `./backend/agent-service`) so the local `agent/` module is accessible.

## Go binary

Go is at `/usr/local/go/bin/go` if not in `PATH`.

## Commands by service

### Root (Docker)
```bash
make docker-build        # build all images
make docker-up           # start all containers
make docker-down         # stop all containers
make docker-logs         # tail all logs
make bootstrap           # build → up → generate → seed → warmup
```

### agent/ (pure AI logic — no HTTP/DB deps)
```bash
make test                # all tests
make vet                 # go vet
make lint                # staticcheck (requires: go install honnef.co/go/tools/cmd/staticcheck@latest)
make fmt-check           # verify formatting (CI mode)
make test-coverage       # HTML coverage report
```

### backend/decision-service
```bash
make test                # all domain tests (./internal/decision/...)
make test-handler        # HTTP handler tests only
make test-grpc           # gRPC handler tests only
make test-coverage       # HTML coverage report
make sqlgen              # regenerate sqlc query code (after changing .sql files)
make swag                # regenerate Swagger docs
make proto               # regenerate gRPC code
make upse-all            # run all pending goose migrations
make downse              # reset all migrations
```

### backend/agent-service
```bash
make test                # all internal tests (miniredis + httptest, no external deps)
make test-coverage       # HTML coverage report
make vet                 # go vet
make build               # CGO_ENABLED=0 → bin/server
```

### backend/{auth,course,registration}-service
```bash
make dev                 # run dev server
make test                # integration tests (./tests/integration)
make sqlgen              # regenerate sqlc
make swag                # regenerate Swagger
make proto               # regenerate gRPC
make upse                # run goose migrations
```

Note: auth/course/registration makefiles have no `vet` or `lint` targets. Run `go vet ./...` manually.

### Frontend apps
```bash
cd frontend && pnpm install && pnpm dev           # student app → :3000
cd rule-management-ui && npm install && npm run dev -- -p 3001  # admin UI → :3001
```

## Architecture

### Service boundaries
```
agent/                     → pure AI logic, no HTTP/DB (imported by agent-service only)
backend/auth-service/      → auth + student identity (9091 HTTP, 50051 gRPC)
backend/course-service/    → course catalog (9092, 50052)
backend/registration-service/ → enrollment workflow, SSE (9093, 50053)
backend/decision-service/  → rule evaluation (9094, 50054)
backend/agent-service/     → AI graph editing, Redis conversations (9095)
```

All services reachable through Nginx at `http://localhost:8081/v1/api`.

Each service has its own PostgreSQL database. Migrations run via goose (shared `backend/goose.Dockerfile`).

### agent/ internal structure
```
agent/
├── agent.go                  → DecisionGraphAgent entrypoint
├── adapter/                  → Gemini API client (function calling)
├── domain/{entities,aggregates,validation}/
├── prompts/                  → system instruction, tool definitions, context builder
├── tools/                    → one file per action; registry in executor.go
└── evaluators/               → pure condition evaluation helpers
```

Adding a tool: create file in `tools/`, implement the toolFn, register in `executor.go` registry map, add schema to `prompts/tool_definitions.go`, update system instruction.

### Decision service DDD layers
```
internal/decision/
├── domain/decision/          → aggregate + value objects + repository interface
├── application/{port,usecase,service}/  → one file per use-case
├── controller/{http,grpc}/   → thin Gin handlers (parse → delegate → respond)
└── infrastructure/{persistence,cache/redis,engine}/
```

Wiring: `internal/initialize/run.go` loads config + Redis + DB → calls `InitRouter`.

### Agent service flow
```
POST /chat/completion
  → handler propagates Authorization header into ctx
  → ModifyGraphUseCase:
      1. GET /decisions/:id from decision-service (HTTP)
      2. Parse payload → DecisionGraph
      3. Load conversation from Redis (if conversationID set)
      4. Agent generates tool calls via Gemini
      5. Execute each tool call against graph
      6. Validate (must have inputNode + outputNode)
      7. PATCH /decisions/:id/graph to decision-service
      8. Save messages to Redis
```

Redis keys: `agent:conv:{id}` (HASH), `agent:conv:{id}:messages` (LIST, capped 200). Both have 24h TTL, refreshed on write.

## Key design rules

1. **`agent/` is transport-agnostic** — never import Gin, HTTP, or backend packages.
2. **One tool per file in `agent/tools/`** — each file exports one toolFn, registered in `executor.go`.
3. **Thin handlers** — controllers parse, delegate, respond. Business logic in use-cases.
4. **`inputSchema` is caller's responsibility** — the agent module never touches a database.
5. **agent-service → decision-service over HTTP only** — `Authorization` header forwarded via context.

## Testing

- `agent/` tests: pure Go, no external services.
- `backend/agent-service` tests: miniredis + httptest, no external services needed.
- `backend/decision-service` tests: require PostgreSQL + Redis or will skip.
- `backend/{auth,course,registration}-service` tests: `./tests/integration` only, require services running.

## CI / deployment

GitLab CI builds only auth, course, and registration services. Decision and agent services are excluded from the CI pipeline.

## See also

- `CLAUDE.md` — detailed architecture, graph data flow, Redis key scheme, dependency injection wiring
- `README.md` — setup prerequisites, troubleshooting, load testing commands
