# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Common Commands

### Docker (whole platform)
```bash
make docker-build       # build all service images
make docker-up          # start all containers in detached mode
make docker-down        # stop and remove containers
make docker-logs        # tail all logs
make bootstrap          # full flow: build → up → generate → seed → warmup
```

### Decision Service (Go)
```bash
cd backend/decision-service

go run ./cmd/server            # run dev server (requires .env)
make dev                       # same via Makefile

# Tests
go test ./internal/decision/... -v -count=1      # all decision domain tests
go test ./internal/decision/controller/http/... -v -count=1  # handler tests
go test ./... -run TestName -v -count=1          # single test by name
make test-coverage                               # HTML coverage report

# Database migrations (requires goose, reads .env for DB URL)
make upse-all     # run all pending decision migrations
make downse       # reset decision migrations

# Code generation
make sqlgen       # regenerate sqlc query code
make swag         # regenerate Swagger docs from annotations
```

### Agent Service (Go — AI graph-modification microservice)
```bash
cd backend/agent-service

go run ./cmd/server            # run dev server (requires .env)
make dev                       # same via Makefile

# Tests (miniredis + httptest — no external services needed)
make test                      # all internal tests with -v
make test-coverage             # HTML coverage report
go test ./... -run TestName -v -count=1  # single test by name

# Build
make build                     # outputs bin/server
```

### Agent module (pure AI logic)
```bash
cd agent
go build ./...    # must build cleanly; no external dependencies on backend/
go vet ./...
go test ./...
```

### Frontend apps
```bash
cd frontend && pnpm install && pnpm dev          # student app → http://localhost:3000
cd rule-management-ui && npm install && npm run dev -- -p 3001  # admin UI → http://localhost:3001
```

Go binary is at `/usr/local/go/bin/go` if not in PATH.

---

## Architecture Overview

### Monorepo layout

| Path | Role |
|---|---|
| `agent/` | Standalone Go module — pure AI logic, no HTTP/DB knowledge |
| `backend/agent-service/` | Go service — AI graph-modification microservice, Redis conversation store |
| `backend/decision-service/` | Go service — HTTP + gRPC + PostgreSQL + Redis |
| `backend/auth-service/` | Authentication and student identity |
| `backend/course-service/` | Course catalog data |
| `backend/registration-service/` | Enrollment workflow, SSE, concurrency control |
| `frontend/` | Student-facing Next.js app |
| `rule-management-ui/` | Decision graph authoring UI (Next.js) |
| `docs/` | Architecture notes, rule design, DB schema |

Services are exposed via Nginx gateway at `http://localhost:8081/v1/api`.

Ports: auth=9091, course=9092, registration=9093, decision=9094, agent=9095 (HTTP); gRPC is +10000 on each.

---

## Agent Module (`/agent`)

The `agent/` directory is a **separate Go module** (`go.mod`) consumed by `backend/agent-service` via a `replace` directive.

**Strict dependency rule:** `agent/` never imports anything from `backend/`. It is transport-agnostic (no Gin, no HTTP, no DB).

```
backend/agent-service  ──imports──>  agent/
agent/                 ──NEVER──>   backend/
```

### Internal structure of `agent/`

```
agent/
├── agent.go                  # DecisionGraphAgent entrypoint
├── adapter/gemini_adapter.go # Gemini API client (function calling)
├── domain/
│   ├── entities/             # Node, Edge, NodeConfig (pure Go structs, no deps)
│   ├── aggregates/           # DecisionGraph aggregate root (add/remove/validate)
│   └── validation/           # CycleDetector, DanglingEdgeDetector, GraphValidator
├── prompts/
│   ├── system_instruction.go # Full system prompt constant
│   ├── tool_definitions.go   # Gemini function-calling schema; ActionResponse, ValidationResult
│   └── context_builder.go    # BuildModifyGraphPrompt(graph, inputSchema, userRequest)
├── tools/
│   ├── executor.go           # registry map + ExecuteAction dispatcher
│   ├── helpers.go            # shared param extractors, error types (AskUserError, RefusalError, ValidationError)
│   └── *.go                  # one file per action (add_node, delete_edge, configure_table, …)
└── evaluators/               # Pure condition/expression evaluation helpers
```

**Adding a new tool:** create one file in `agent/tools/`, implement `func(ctx, *DecisionGraph, map[string]interface{}) (*DecisionGraph, error)`, register it in the `registry` map in `executor.go`, add its Gemini schema to `tool_definitions.go`, and update the system instruction if needed.

---

## Decision Service (`/backend/decision-service`)

DDD-layered Go service. One bounded context inside `internal/`:

### `decision/` — Rule management domain
Manages CRUD, versioning, validation, and caching of decision definitions (JSON graphs stored as `payload` bytes). Exposes HTTP + gRPC.

```
internal/decision/
├── domain/decision/      # Aggregate root DecisionDefinition + value objects + repository interface
├── application/
│   ├── port/             # Inbound/outbound port interfaces
│   ├── usecase/          # One file per use-case (create, execute, rollback, …)
│   └── service/          # DecisionApplicationService orchestrates use-cases
├── controller/
│   ├── http/             # Gin handlers (thin: parse → service → respond)
│   └── grpc/             # gRPC server implementation
└── infrastructure/
    ├── persistence/      # sqlc-generated queries + repository implementations
    ├── cache/redis/      # Redis cache manager
    └── engine/           # Zen Engine executor (gorules/zen-go) for graph evaluation
```

AI graph modification has been extracted to `backend/agent-service/` (separate microservice).

### Dependency injection and wiring

All wiring happens in `internal/initialize/`:
- `run.go` — loads config, initialises Redis + DB, calls `InitRouter`
- `service.go` — `InitDecision` and `InitDecisionHandler` factory functions
- `router.go` — registers Gin routes for the decision bounded context

### Code generation

- **sqlc** — SQL → Go query methods. Config in `sqlc.yaml`. Run `make sqlgen` after changing `.sql` files in `infrastructure/persistence/*/sqlc/`.
- **Swagger** — annotations on handlers, generated to `cmd/swag/docs/`. Run `make swag`.
- **protoc** — proto files in `internal/decision/proto/`. Run `make proto`.
- **goose** — migration files in `internal/decision/infrastructure/persistence/decision/schema/`.

---

## Agent Service (`/backend/agent-service`)

Standalone Go microservice that handles AI-driven graph editing. It communicates with decision-service over HTTP and stores conversation history in Redis (no Postgres dependency).

```
backend/agent-service/
├── internal/
│   ├── domain/
│   │   ├── ai/               # Provider-agnostic ToolCall, ChatMessage types and typed Error codes
│   │   ├── entities/         # Conversation, Message domain entities
│   │   ├── repository/       # ConversationRepository interface
│   │   └── service/          # DecisionAgentService interface, HistoryConverter, SanitizeUserMessage
│   ├── application/
│   │   ├── dto/              # ModifyGraphCommand, ModifyGraphResult, SSEEvent
│   │   ├── service/          # AgentService interface + impl (delegates to use case)
│   │   └── usecase/          # ModifyGraphUseCase — main orchestration (Execute + ExecuteStream)
│   ├── controller/
│   │   ├── dto/              # CompletionRequest + ToCommand mapper
│   │   └── http/             # AgentHandler + router (POST /chat/completion[/stream])
│   └── infrastructure/
│       ├── client/decision/  # HTTP client for decision-service (GetDecision, UpdateDecisionGraph)
│       ├── persistence/redis/ # Redis-backed ConversationRepository (list + HASH, 24h TTL)
│       └── service/          # DecisionAgentServiceImpl wraps agent/adapter.GeminiAdapter
└── initialize/               # Config, Logger, Redis, wiring (InitAgentHandler), Router, Run
```

### Graph data flow (AI modification path)

```
POST /v1/api/chat/completion
  → AgentHandler — propagates Authorization header into context
  → ModifyGraphUseCase.Execute / ExecuteStream
      1. decisionClient.GetDecision(id) → HTTP GET decision-service
      2. Parse JSON payload → agentAggregates.DecisionGraph
      3. Load conversation history from Redis (if conversationID set)
      4. agent.GenerateActions / GenerateActionsWithHistory → []ToolCall
      5. For each ToolCall: agentTools.ExecuteAction → updated graph
         • AskUserError     → NeedsClarification result / SSE event
         • RefusalError     → error result / SSE event
         • ValidationError  → rollback + error
      6. validateGraph (must have inputNode + outputNode)
      7. modifiedGraph.ToJSON() → decisionClient.UpdateDecisionGraph
         → HTTP PATCH /decisions/:id/graph on decision-service
      8. SaveMessage(user + model) to Redis conversation list
```

### Redis key scheme

| Key pattern | Type | Contents |
|---|---|---|
| `agent:conv:{id}` | HASH | title, created_at, updated_at |
| `agent:conv:{id}:messages` | LIST | JSON-encoded Message structs (capped at 200) |

Both keys share the same TTL (default 24 h), refreshed on every message write.

### Docker build note

The build context for agent-service is the **repo root** (`.`) so the local `agent/` module (referenced via `replace ../../agent` in `go.mod`) is accessible:

```yaml
build:
  context: .
  dockerfile: backend/agent-service/Dockerfile
```

---

## Key Design Constraints

1. **`agent/` is transport-agnostic.** It must never import `gin`, `net/http`, or backend packages. The `agent/go.mod` has no `backend/` replace directive.

2. **One tool per file in `agent/tools/`.** Each file exports one function matching `toolFn` signature. Register in `executor.go` registry. This keeps PRs isolated.

3. **Thin handlers.** Gin handlers should only parse, delegate, and respond — no business logic. Decision logic lives in use-cases; AI orchestration lives in `ModifyGraphUseCase`.

4. **`inputSchema` is the caller's responsibility.** `ContextBuilder.BuildModifyGraphPrompt` requires the caller (use-case) to pass the schema string fetched from `decision.InputSchema()`. The agent module never touches the database.

5. **SSE streaming.** `ModifyGraphUseCase.ExecuteStream` sends typed `dto.SSEEvent` values through a channel; the handler reads and flushes them. `ExecuteStream` owns the channel lifetime (closes on return).

6. **Conversation history lives in Redis, not Postgres.** `ConversationRepository` uses an RPUSH list capped at 200 entries per conversation, with a 24-hour TTL refreshed on every write. The agent module is never aware of persistence.

7. **agent-service → decision-service over HTTP.** `decisionClient.Client` calls `GET /v1/api/decisions/:id` to load a graph and `PATCH /v1/api/decisions/:id/graph` to persist the modified payload. The `Authorization` header is forwarded from the end-user request via `context.Context`.
