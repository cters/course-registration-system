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

### Decision Service (Go — primary service being developed)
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
make upse-all     # run all pending migrations (decision + agent tables)
make downse       # reset decision migrations

# Code generation
make sqlgen       # regenerate sqlc query code
make swag         # regenerate Swagger docs from annotations
```

### Agent module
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
| `backend/decision-service/` | Go service — HTTP + gRPC + PostgreSQL + Redis |
| `backend/auth-service/` | Authentication and student identity |
| `backend/course-service/` | Course catalog data |
| `backend/registration-service/` | Enrollment workflow, SSE, concurrency control |
| `frontend/` | Student-facing Next.js app |
| `rule-management-ui/` | Decision graph authoring UI (Next.js) |
| `docs/` | Architecture notes, rule design, DB schema |

Services are exposed via Nginx gateway at `http://localhost:8081/v1/api`.

Ports: auth=9091, course=9092, registration=9093, decision=9094 (HTTP); gRPC is +10000 on each.

---

## Agent Module (`/agent`)

The `agent/` directory is a **separate Go module** (`go.mod`) consumed by `backend/decision-service` via a `replace` directive.

**Strict dependency rule:** `agent/` never imports anything from `backend/`. It is transport-agnostic (no Gin, no HTTP, no DB).

```
backend/decision-service  ──imports──>  agent/
agent/                    ──NEVER──>   backend/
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

DDD-layered Go service. Two bounded contexts live inside `internal/`:

### 1. `decision/` — Rule management domain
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

### 2. `decision-agent/` — AI graph-modification domain
Handles AI-driven graph editing via Gemini function calling.

```
internal/decision-agent/
├── domain/
│   ├── service/AgentService.go   # DecisionAgentService interface (GenerateActions, GenerateActionsWithHistory)
│   ├── entities/                 # Conversation, Message (persistence-only; not the graph model)
│   ├── repository/               # AgentRepository interface (conversation persistence)
│   └── validation/               # Graph structural validators (delegates to agent module)
├── application/
│   ├── usecase/modify_graph.go   # Orchestrates: load → AI → execute tools → validate → persist
│   ├── dto/                      # ModifyGraphCommand, ModifyGraphResult, SSEEvent types
│   └── service/                  # AgentService application interface + impl
├── controller/http/              # Gin handler for /agent endpoints; SSE streaming
└── infrastructure/
    ├── service/AgentServiceImpl.go  # Implements domain AgentService; wraps agent/adapter.GeminiAdapter
    └── persistence/                 # Conversation/message repository implementations
```

### Dependency injection and wiring

All wiring happens in `internal/initialize/`:
- `run.go` — loads config, initialises Redis + DB + Gemini adapter, calls `InitRouter`
- `service.go` — `InitAgentHandler` and `InitDecision` factory functions
- `router.go` — registers Gin routes for both bounded contexts

The Gemini adapter is created once (`agentAdapter.NewGeminiAdapter`) and passed down; it is the agent module's type, not a local copy.

### Graph data flow (AI modification path)

```
POST /agent/modify
  → AgentHandler (parse DTO)
  → AgentServiceImpl (application layer)
  → ModifyGraphUseCase.Execute / ExecuteStream
      1. Load DecisionDefinition from DB → parse JSON payload to agentAggregates.DecisionGraph
      2. Fetch decision.InputSchema() as string
      3. agent.GenerateActions(ctx, graph, inputSchema, userRequest) → []*genai.FunctionCall
      4. For each FunctionCall: agentTools.ExecuteAction(ctx, graph, actionResp) → updated graph
         • AskUserError  → return NeedsClarification SSE event
         • RefusalError  → return error SSE event
         • ValidationError → rollback + return error SSE event
      5. validateGraph (must have inputNode + outputNode)
      6. decision.UpdateGraph(modifiedGraph) → ToJSON() → UpdatePayload
      7. decisionRepo.Update → persist
```

### Code generation

- **sqlc** — SQL → Go query methods. Config in `sqlc.yaml`. Run `make sqlgen` after changing `.sql` files in `infrastructure/persistence/*/sqlc/`.
- **Swagger** — annotations on handlers, generated to `cmd/swag/docs/`. Run `make swag`.
- **protoc** — proto files in `internal/decision/proto/`. Run `make proto`.
- **goose** — migration files in `internal/decision/infrastructure/persistence/decision/schema/` and `internal/decision-agent/infrastructure/persistence/schema/`.

---

## Key Design Constraints

1. **`agent/` is transport-agnostic.** It must never import `gin`, `net/http`, or backend packages. The `agent/go.mod` has no `backend/` replace directive.

2. **One tool per file in `agent/tools/`.** Each file exports one function matching `toolFn` signature. Register in `executor.go` registry. This keeps PRs isolated.

3. **Thin handlers.** Gin handlers should only parse, delegate, and respond — no business logic. Decision logic lives in use-cases; AI orchestration lives in `ModifyGraphUseCase`.

4. **`inputSchema` is the caller's responsibility.** `ContextBuilder.BuildModifyGraphPrompt` requires the caller (use-case) to pass the schema string fetched from `decision.InputSchema()`. The agent module never touches the database.

5. **SSE streaming.** `ModifyGraphUseCase.ExecuteStream` sends typed `dto.SSEEvent` values through a channel; the handler reads and flushes them. `ExecuteStream` owns the channel lifetime (closes on return).

6. **Session state is the backend's responsibility.** Conversation history is stored in the `conversations`/`messages` tables by `AgentRepository`, not inside the agent module.
