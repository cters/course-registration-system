# Nguyên tắc thiết kế: Agent & Backend

Tài liệu này mô tả các nguyên tắc thiết kế bắt buộc tuân thủ khi phát triển hai thành phần chính của hệ thống: `agent/` (logic AI agent) và `backend/` (HTTP API server với Gin). Mục tiêu là giữ codebase dễ test, dễ mở rộng, và tách biệt rõ ràng giữa **trí tuệ của agent** và **cơ chế truyền tải HTTP**.

---

## 1. Nguyên tắc chung cho toàn dự án

### 1.1. Separation of Concerns (Tách biệt trách nhiệm)

Mỗi package chỉ có **một lý do để thay đổi**:

- `agent/` thay đổi khi **logic AI** thay đổi (prompt mới, tool mới, sub-agent mới).
- `backend/` thay đổi khi **cách expose API** thay đổi (endpoint mới, auth mới, format response mới).

Không bao giờ trộn lẫn hai thứ này trong cùng một file.

### 1.2. Dependency Direction (Hướng phụ thuộc)

```
backend/  ──PHỤ THUỘC──>  agent/
agent/    ──KHÔNG──>  backend/
```

Package `agent/` **tuyệt đối không được** import bất cứ thứ gì từ `backend/`, `gin`, hay biết về HTTP. Ngược lại thì được phép.

Lý do: agent phải tái sử dụng được trong CLI tool, cron job, gRPC server, message queue consumer — không bị khóa vào một transport cụ thể.

### 1.3. Explicit over Implicit (Rõ ràng hơn ngầm định)

- Không dùng biến global, không dùng `init()` để load config.
- Mọi dependency (model name, API key, session service) truyền qua **constructor** hoặc **function argument**.
- Dễ test vì có thể inject mock.

### 1.4. Fail Fast at Startup

Những lỗi có thể phát hiện sớm (thiếu env var, model không tồn tại, tool schema sai) phải gây `log.Fatal` ngay khi `main()` khởi động — không để đến khi user gửi request đầu tiên mới phát hiện.

---

## 2. Nguyên tắc thiết kế cho folder `agent/`

### 2.1. Agent là "thuần logic", không biết gì về HTTP

**ĐÚNG:**
```go
package agent

func NewRootAgent(modelName string) (*agents.LlmAgent, error) { ... }
```

**SAI:**
```go
package agent

import "github.com/gin-gonic/gin" // ❌ Cấm

func HandleChat(c *gin.Context) { ... } // ❌ Logic HTTP không thuộc về đây
```

Nếu agent cần context (timeout, cancellation), nhận qua `context.Context` — đây là chuẩn Go, không phụ thuộc HTTP.

### 2.2. Mỗi tool một file

Trong `agent/tools/`, mỗi tool được định nghĩa trong một file riêng:

```
agent/tools/
├── weather.go      # get_weather tool
├── search.go       # web_search tool
├── database.go     # query_db tool
└── tools.go        # (optional) registry tập hợp tất cả tool
```

**Lý do:**
- Code review dễ: PR thêm tool mới chỉ tạo 1 file, không đụng file khác.
- Test cô lập: mỗi tool có file test riêng (`weather_test.go`).
- Tránh file `tools.go` phình to 2000 dòng.

Mỗi file tool nên export **một hàm constructor** trả về `tools.Tool`, không export biến global:

```go
// agent/tools/weather.go
func WeatherTool() tools.Tool {
    return tools.NewFunctionTool("get_weather", "...", getWeather)
}

func getWeather(ctx context.Context, in WeatherInput) (WeatherOutput, error) { ... }
```

### 2.3. Tool phải là pure function khi có thể

Tool function lý tưởng:
- Nhận input qua struct có `json` tag rõ ràng.
- Trả output qua struct, không trả `map[string]any`.
- Không có side effect ngoài việc gọi API bên ngoài đã khai báo.
- Không đọc env var, không đọc file config bên trong — nhận dependency qua closure nếu cần.

**Khi tool cần dependency (DB, HTTP client):** dùng closure factory pattern:

```go
func DatabaseTool(db *sql.DB) tools.Tool {
    queryFn := func(ctx context.Context, in QueryInput) (QueryOutput, error) {
        return runQuery(ctx, db, in)
    }
    return tools.NewFunctionTool("query_db", "...", queryFn)
}
```

### 2.4. Prompt tách khỏi code

Tất cả system instruction, few-shot examples, template nằm trong `agent/prompts/`:

```
agent/prompts/
├── system.go           // const SystemPrompt = `...`
├── researcher.go       // prompt cho sub-agent researcher
└── examples.go         // few-shot examples
```

**Lý do:** prompt engineering là công việc lặp lại nhiều lần, cần diff rõ ràng trên git. Nhúng prompt giữa code Go làm diff khó đọc.

Với prompt dài, dùng `//go:embed`:

```go
package prompts

import _ "embed"

//go:embed system.txt
var SystemPrompt string
```

### 2.5. Sub-agent khi có "nhiều vai trò"

Dùng sub-agent (đặt trong `agent/subagents/`) khi:
- Quy trình có **các bước phân biệt rõ** (research → write → review).
- Mỗi bước cần **prompt khác nhau** đáng kể.
- Mỗi bước cần **tool set khác nhau**.

**Không dùng sub-agent khi:** chỉ cần một agent với nhiều tool — lúc đó cứ giữ phẳng, đừng over-engineer.

Mỗi sub-agent cũng tuân thủ nguyên tắc "một file một vai trò":

```go
// agent/subagents/researcher.go
func NewResearcher(modelName string) *agents.LlmAgent {
    return &agents.LlmAgent{
        Name:        "researcher",
        Description: "Tìm kiếm và tổng hợp thông tin từ web.",
        Instruction: prompts.ResearcherPrompt,
        Tools:       []tools.Tool{tools.SearchTool()},
    }
}
```

### 2.6. Callback cho cross-cutting concerns

Logging, metrics, content filtering, PII redaction — không nhúng vào từng tool. Dùng callback của ADK:

```
agent/callbacks/
├── logging.go      // BeforeModel, AfterModel để log
├── metrics.go      // đếm token, đo latency
└── safety.go       // filter nội dung nhạy cảm
```

Đăng ký callback trong `NewRootAgent`, không đăng ký rải rác.

### 2.7. Không quản lý session trong `agent/`

Session state là trách nhiệm của **caller** (tức là `backend/` hoặc CLI). Package `agent/` chỉ định nghĩa **cấu trúc** agent, không tự tạo `SessionService`, không tự giữ state.

Điều này giúp cùng một agent có thể chạy với `InMemorySessionService` (dev), `DatabaseSessionService` (prod), hoặc `RedisSessionService` (scale).

---

## 3. Nguyên tắc thiết kế cho folder `backend/`

### 3.1. Cấu trúc layered: Handler → Service → Agent

```
HTTP Request
    ↓
[Middleware]     (auth, rate limit, logging)
    ↓
[Handler]        (parse request, validate, format response)
    ↓
[Service]        (business logic, gọi Runner, xử lý event)
    ↓
[Agent + Runner] (ADK-Go)
```

**Mỗi lớp có một trách nhiệm duy nhất:**

| Lớp | Trách nhiệm | KHÔNG làm |
|-----|-------------|-----------|
| Handler | Parse JSON, validate DTO, gọi service, format response | Business logic, gọi Runner trực tiếp |
| Service | Business logic, orchestration, quản lý session | Biết về `*gin.Context`, đọc header HTTP |
| Agent | Logic AI (đã nói ở phần 2) | Biết về HTTP, service, handler |

### 3.2. Handler mỏng (thin handler)

Handler lý tưởng dài **10-30 dòng**. Nếu dài hơn, nhiều khả năng business logic đang lẫn vào handler.

**ĐÚNG:**
```go
func (h *ChatHandler) Send(c *gin.Context) {
    var req models.ChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    resp, err := h.svc.Chat(c.Request.Context(), req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, resp)
}
```

**SAI:** handler tự gọi `runner.Run(...)`, tự lặp qua event, tự tạo session — đây là việc của service.

### 3.3. Service không biết về `*gin.Context`

Service nhận `context.Context` (standard Go), không nhận `*gin.Context`. Nhờ vậy:
- Service test được mà không cần spin up Gin.
- Service tái sử dụng được cho gRPC, CLI, worker.

**ĐÚNG:**
```go
func (s *AgentService) Chat(ctx context.Context, req models.ChatRequest) (*models.ChatResponse, error)
```

**SAI:**
```go
func (s *AgentService) Chat(c *gin.Context) // ❌ Lock vào Gin
```

### 3.4. DTO tách khỏi domain model

Trong `backend/internal/models/`:
- `request.go`: struct cho request body (có `binding` tag cho validation).
- `response.go`: struct cho response (có `json` tag cho serialization).

Không dùng struct của ADK-Go trực tiếp làm response — nó có thể đổi giữa các phiên bản và lộ chi tiết nội bộ. Luôn có một lớp DTO làm buffer:

```go
type ChatResponse struct {
    Reply     string     `json:"reply"`
    ToolCalls []ToolCall `json:"tool_calls,omitempty"`
    SessionID string     `json:"session_id"`
}
```

### 3.5. Middleware cho cross-cutting concerns

Mọi thứ áp dụng cho **nhiều endpoint** phải ở middleware, không lặp trong từng handler:

| Middleware | Trách nhiệm |
|------------|-------------|
| `Logger` | Log method, path, status, latency |
| `Recovery` | Bắt panic, trả 500 thay vì crash |
| `CORS` | Set header CORS |
| `Auth` | Verify API key / JWT |
| `RateLimit` | Giới hạn request/phút theo IP hoặc user |
| `RequestID` | Gắn UUID vào mỗi request để trace log |

Thứ tự đăng ký middleware quan trọng: `Recovery` luôn đầu tiên, `Auth` trước `RateLimit` (để không đếm request của kẻ tấn công chưa auth).

### 3.6. Config tập trung, load một lần

`backend/internal/config/config.go` load toàn bộ env var **một lần** khi khởi động:

```go
type Config struct {
    Addr        string
    ModelName   string
    APIKey      string
    DatabaseURL string
    LogLevel    string
}

func Load() *Config { ... }
```

Các package khác nhận `*Config` qua constructor, không tự gọi `os.Getenv(...)` rải rác.

**Lý do:** khi deploy thiếu env var, lỗi xuất hiện ngay khi khởi động, không phải khi user request đến một endpoint cụ thể.

### 3.7. Streaming (SSE) cho response dài

Với LLM, response có thể mất 10-30 giây. Không nên bắt user chờ request HTTP đồng bộ.

- `POST /api/chat` — trả JSON một lần (cho client đơn giản, test).
- `POST /api/chat/stream` — Server-Sent Events, trả token dần khi agent sinh ra.

Service expose cả hai dạng: `Chat(ctx, req) (*Response, error)` và `ChatStream(ctx, req) (<-chan Event, error)`.

### 3.8. Error handling nhất quán

Định nghĩa một format error response duy nhất cho toàn bộ API:

```json
{
    "error": {
        "code": "INVALID_REQUEST",
        "message": "message is required",
        "request_id": "abc-123"
    }
}
```

Không để mỗi handler trả một format khác nhau. Dùng helper `response.Error(c, code, msg)` để đảm bảo đồng nhất.

**Phân biệt loại lỗi:**
- `4xx`: lỗi do client (thiếu field, unauth, quota) — không cần log mức ERROR.
- `5xx`: lỗi do server (agent crash, DB down) — log ERROR kèm stack trace.

### 3.9. `internal/` để ẩn chi tiết cài đặt

Code trong `backend/internal/` không import được từ module khác — đây là convention Go. Dùng nó để giữ API contract rõ ràng: chỉ những gì ngoài `internal/` mới là public.

### 3.10. Observability từ ngày đầu

Không đợi đến khi có bug production mới thêm log/metric. Ngay từ đầu phải có:

- **Structured logging** (JSON log với `slog` hoặc `zap`), không dùng `fmt.Println`.
- **Request ID** trong mọi log line để trace một request xuyên nhiều layer.
- **Metrics**: số request, latency p50/p95/p99, số token tiêu thụ, tỷ lệ lỗi.
- **Health check** (`/health`) trả 200 nếu agent + DB + dependencies đều OK.

---

## 4. Quy tắc testing

### 4.1. `agent/` test bằng unit test thuần

Tool là pure function → test trực tiếp không cần mock LLM:

```go
func TestGetWeather(t *testing.T) {
    out, err := getWeather(context.Background(), WeatherInput{City: "Tokyo"})
    require.NoError(t, err)
    require.Equal(t, "Tokyo", out.City)
}
```

Agent end-to-end (có gọi LLM thật) chỉ chạy trong integration test, gắn build tag `//go:build integration`.

### 4.2. `backend/` test bằng `httptest` + mock service

Handler test không cần chạy agent thật — mock `AgentService`:

```go
type mockAgentSvc struct{ resp *models.ChatResponse }
func (m *mockAgentSvc) Chat(ctx context.Context, req models.ChatRequest) (*models.ChatResponse, error) {
    return m.resp, nil
}
```

Nhờ service là interface, swap mock dễ dàng.

---

## 5. Checklist khi thêm feature mới

### Thêm tool mới:
- [ ] Tạo file riêng trong `agent/tools/`
- [ ] Input/output là struct có `json` tag
- [ ] Viết unit test cho tool function
- [ ] Đăng ký tool trong `NewRootAgent`
- [ ] Cập nhật system prompt nếu cần hướng dẫn khi dùng tool

### Thêm endpoint mới:
- [ ] Định nghĩa DTO trong `backend/internal/models/`
- [ ] Thêm method vào service tương ứng
- [ ] Tạo handler mỏng trong `backend/internal/handlers/`
- [ ] Đăng ký route trong `router.go`
- [ ] Viết test cho handler với mock service
- [ ] Cập nhật tài liệu API (OpenAPI/README)

### Thêm sub-agent mới:
- [ ] Tạo file trong `agent/subagents/`
- [ ] Prompt riêng trong `agent/prompts/`
- [ ] Đăng ký vào `SubAgents` của root agent
- [ ] Cập nhật system prompt root để biết khi nào route sang sub-agent này

---

## 6. Anti-patterns cần tránh

| Anti-pattern | Vấn đề | Cách đúng |
|--------------|--------|-----------|
| Agent import `gin` | Lock agent vào HTTP, không tái sử dụng được | Agent chỉ nhận `context.Context` |
| Handler gọi `runner.Run(...)` trực tiếp | Business logic lẫn vào HTTP layer | Đưa vào service |
| Tool đọc `os.Getenv` bên trong | Khó test, khó inject mock | Nhận dependency qua closure |
| Prompt nhúng giữa code Go | Diff git khó đọc, prompt engineer khó sửa | Tách ra `prompts/` package |
| Một file `tools.go` chứa 20 tool | Merge conflict, khó review | Mỗi tool một file |
| Session service khởi tạo trong `agent/` | Không swap được backend store | Khởi tạo ở `main.go`, inject vào Runner |
| Trả struct ADK-Go làm response | Lộ chi tiết nội bộ, khó version API | Luôn có lớp DTO riêng |
| `fmt.Println` để log | Không structured, không search được | Dùng `slog`/`zap` với JSON format |
| Global variable cho config | Khó test, khó reload | Load một lần, pass qua constructor |
| Middleware logic nhét trong handler | Lặp code, dễ quên | Viết middleware, đăng ký ở router |

---

## 7. Tóm tắt một câu

> **`agent/` là "bộ não" — thuần logic AI, không biết gì về mạng. `backend/` là "miệng và tai" — chỉ lo nhận/trả HTTP, đẩy mọi quyết định xuống service và agent.**

Giữ vững ranh giới này là điều kiện tiên quyết để hệ thống mở rộng được về sau.