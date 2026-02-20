package http_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	agentdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
	controllerdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/controller/dto"
	agenthttp "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/controller/http"
)

// ==================== SSE Helpers ====================

// sseEvent represents a parsed Server-Sent Event
type sseEvent struct {
	EventType string
	Data      string
}

// parseSSEEvents reads an SSE response body and returns parsed events.
func parseSSEEvents(t *testing.T, body string) []sseEvent {
	t.Helper()
	var events []sseEvent
	scanner := bufio.NewScanner(strings.NewReader(body))

	var currentEvent sseEvent
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "event: ") {
			currentEvent.EventType = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			currentEvent.Data = strings.TrimPrefix(line, "data: ")
		} else if line == "" && currentEvent.EventType != "" {
			// Empty line marks end of an event
			events = append(events, currentEvent)
			currentEvent = sseEvent{}
		} else if strings.HasPrefix(line, ": ") {
			// Comment (heartbeat) — skip
			continue
		}
	}
	return events
}

// parseSSEEventPayload deserialises the data field of an SSE event.
func parseSSEEventPayload(t *testing.T, data string) agentdto.SSEEvent {
	t.Helper()
	var evt agentdto.SSEEvent
	err := json.Unmarshal([]byte(data), &evt)
	require.NoError(t, err, "Failed to parse SSE event data: %s", data)
	return evt
}

func performSSERequest(r *gin.Engine, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest("POST", "/v1/api/chat/completion/stream", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func performSSEAuthRequest(r *gin.Engine, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest("POST", "/v1/api/chat/completion/stream", &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ==================== SSE Tests ====================

// --- 1. Route Registration ---

func TestCompletionStream_RouteExists(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	// Stub the stream to immediately close the channel
	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSERequest(r, body)

	// Should NOT be 404
	assert.NotEqual(t, http.StatusNotFound, w.Code)
}

// --- 2. SSE Headers ---

func TestCompletionStream_SetSSEHeaders(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSERequest(r, body)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
	assert.Equal(t, "keep-alive", w.Header().Get("Connection"))
	assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))
}

// --- 3. Invalid request body ---

func TestCompletionStream_InvalidBody_Returns400(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	w := performSSERequest(r, map[string]string{"invalid": "body"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockService.AssertNotCalled(t, "CompletionStream", mock.Anything, mock.Anything, mock.Anything)
}

func TestCompletionStream_MissingDecisionID_Returns400(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	body := map[string]string{
		"conversation_id": "conv-1",
		"user_message":    "hello",
	}
	w := performSSERequest(r, body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCompletionStream_EmptyBody_Returns400(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	req, _ := http.NewRequest("POST", "/v1/api/chat/completion/stream", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- 4. Full SSE event stream ---

func TestCompletionStream_EmitsThinkingAndDoneEvents(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_generating", Message: "Analyzing..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventDone, Payload: agentdto.ModifyGraphResult{Success: true}}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSERequest(r, body)

	assert.Equal(t, http.StatusOK, w.Code)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 2)
	assert.Equal(t, "thinking", events[0].EventType)
	assert.Equal(t, "done", events[1].EventType)
}

func TestCompletionStream_EmitsActionEvents(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_generating", Message: "Analyzing..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionStarted, Action: "add_node", Index: 1, Total: 2}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionComplete, Action: "add_node", Index: 1, Total: 2, Status: "success"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionStarted, Action: "add_edge", Index: 2, Total: 2}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionComplete, Action: "add_edge", Index: 2, Total: 2, Status: "success"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventGraphUpdated, Message: "Graph updated"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventDone, Payload: agentdto.ModifyGraphResult{Success: true}}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a decision table connected to output",
	}
	w := performSSERequest(r, body)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 7)
	assert.Equal(t, "thinking", events[0].EventType)
	assert.Equal(t, "action_started", events[1].EventType)
	assert.Equal(t, "action_completed", events[2].EventType)
	assert.Equal(t, "action_started", events[3].EventType)
	assert.Equal(t, "action_completed", events[4].EventType)
	assert.Equal(t, "graph_updated", events[5].EventType)
	assert.Equal(t, "done", events[6].EventType)
}

// --- 5. Error events ---

func TestCompletionStream_EmitsErrorEvent(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "load_decision", Message: "Loading..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventError, Message: "decision not found"}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "999",
		ConversationID: "conv-1",
		UserMessage:    "do something",
	}
	w := performSSERequest(r, body)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 2)
	assert.Equal(t, "error", events[1].EventType)

	evt := parseSSEEventPayload(t, events[1].Data)
	assert.Contains(t, evt.Message, "decision not found")
}

// --- 6. Clarification events ---

func TestCompletionStream_EmitsClarificationEvent(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_generating", Message: "Analyzing..."}
			ch <- agentdto.SSEEvent{
				Type: agentdto.SSEEventClarification,
				Payload: agentdto.ModifyGraphResult{
					NeedsClarification: true,
					Question:           "Which node type?",
					Options:            []string{"decisionTable", "expression"},
				},
			}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventDone}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSERequest(r, body)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 3)
	assert.Equal(t, "clarification", events[1].EventType)
}

// --- 7. Event JSON format ---

func TestCompletionStream_EventDataIsValidJSON(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			ch <- agentdto.SSEEvent{
				Type:    agentdto.SSEEventActionStarted,
				Action:  "add_node",
				Index:   1,
				Total:   3,
				Message: "Executing add_node (1/3)...",
			}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add nodes",
	}
	w := performSSERequest(r, body)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 1)

	// Parse the JSON data
	var data map[string]interface{}
	err := json.Unmarshal([]byte(events[0].Data), &data)
	require.NoError(t, err)
	assert.Equal(t, "action_started", data["type"])
	assert.Equal(t, "add_node", data["action"])
	assert.Equal(t, float64(1), data["index"])
	assert.Equal(t, float64(3), data["total"])
}

// --- 8. Validate/Persist events ---

func TestCompletionStream_FullPipeline_AllEventTypes(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			// Simulate full pipeline
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "load_decision", Message: "Loading..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "parse_graph", Message: "Parsing..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "sanitize", Message: "Sanitizing..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_generating", Message: "AI analyzing..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_complete", Message: "AI generated 1 action(s)"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionStarted, Action: "add_node", Index: 1, Total: 1}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventActionComplete, Action: "add_node", Index: 1, Total: 1, Status: "success"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventValidating, Step: "full_validation", Message: "Validating..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventPersisting, Step: "saving", Message: "Saving..."}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventGraphUpdated, Message: "Graph updated"}
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventDone, Payload: agentdto.ModifyGraphResult{Success: true}}
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a decision table",
	}
	w := performSSERequest(r, body)

	events := parseSSEEvents(t, w.Body.String())
	require.Len(t, events, 11)

	// Check all expected event types appear in order
	expectedTypes := []string{
		"thinking", "thinking", "thinking", "thinking", "thinking",
		"action_started", "action_completed",
		"validating", "persisting",
		"graph_updated", "done",
	}
	for i, expected := range expectedTypes {
		assert.Equal(t, expected, events[i].EventType, "Event %d type mismatch", i)
	}
}

// --- 9. Auth tests for stream ---

func TestCompletionStream_NoToken_Returns401(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupAuthTestRouter(handler)

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSEAuthRequest(r, "", body)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	mockService.AssertNotCalled(t, "CompletionStream", mock.Anything, mock.Anything, mock.Anything)
}

func TestCompletionStream_ValidToken_AllowsRequest(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupAuthTestRouter(handler)

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			close(ch)
		}).Return()

	token := createHandlerTestToken(t, 42, "admin")
	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}
	w := performSSEAuthRequest(r, token, body)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertCalled(t, "CompletionStream", mock.Anything, mock.Anything, mock.Anything)
}

// --- 10. Command mapping ---

func TestCompletionStream_PassesCorrectCommand(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	var capturedCmd agentdto.ModifyGraphCommand
	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			capturedCmd = args.Get(1).(agentdto.ModifyGraphCommand)
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-abc",
		UserMessage:    "add an input node",
	}
	w := performSSERequest(r, body)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "42", capturedCmd.DecisionID)
	assert.Equal(t, "conv-abc", capturedCmd.ConversationID)
	assert.Equal(t, "add an input node", capturedCmd.Message)
}

// --- 11. Client disconnect ---

func TestCompletionStream_ClientDisconnect_GracefulStop(t *testing.T) {
	mockService := new(MockAgentService)
	handler := agenthttp.NewAgentHandler(mockService)
	r := setupTestRouter(handler)

	ctx, cancel := context.WithCancel(context.Background())

	mockService.On("CompletionStream", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ch := args.Get(2).(chan<- agentdto.SSEEvent)
			// Simulate client disconnect mid-stream
			ch <- agentdto.SSEEvent{Type: agentdto.SSEEventThinking, Step: "ai_generating", Message: "Analyzing..."}
			cancel() // Client disconnects
			close(ch)
		}).Return()

	body := controllerdto.CompletionRequest{
		DecisionID:     "42",
		ConversationID: "conv-1",
		UserMessage:    "add a node",
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", "/v1/api/chat/completion/stream", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Should not hang — the handler should exit gracefully
	mockService.AssertCalled(t, "CompletionStream", mock.Anything, mock.Anything, mock.Anything)
}

// --- 12. SSEEvent DTO tests ---

func TestSSEEvent_JSON_SerializesCorrectly(t *testing.T) {
	event := agentdto.SSEEvent{
		Type:    agentdto.SSEEventActionStarted,
		Action:  "add_node",
		Index:   1,
		Total:   3,
		Message: "Executing add_node (1/3)...",
	}

	jsonStr := event.JSON()
	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &parsed)
	require.NoError(t, err)
	assert.Equal(t, "action_started", parsed["type"])
	assert.Equal(t, "add_node", parsed["action"])
	assert.Equal(t, float64(1), parsed["index"])
	assert.Equal(t, float64(3), parsed["total"])
}

func TestSSEEvent_JSON_OmitsEmptyFields(t *testing.T) {
	event := agentdto.SSEEvent{
		Type:    agentdto.SSEEventDone,
		Message: "Complete",
	}

	jsonStr := event.JSON()
	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &parsed)
	require.NoError(t, err)

	// Empty string/zero fields should be omitted
	_, hasAction := parsed["action"]
	assert.False(t, hasAction, "Empty action should be omitted")
	_, hasIndex := parsed["index"]
	assert.False(t, hasIndex, "Zero index should be omitted")
}

func TestSSEEventType_Constants(t *testing.T) {
	// Verify event type string values for SSE protocol compatibility
	assert.Equal(t, agentdto.SSEEventType("thinking"), agentdto.SSEEventThinking)
	assert.Equal(t, agentdto.SSEEventType("action_started"), agentdto.SSEEventActionStarted)
	assert.Equal(t, agentdto.SSEEventType("action_completed"), agentdto.SSEEventActionComplete)
	assert.Equal(t, agentdto.SSEEventType("validating"), agentdto.SSEEventValidating)
	assert.Equal(t, agentdto.SSEEventType("persisting"), agentdto.SSEEventPersisting)
	assert.Equal(t, agentdto.SSEEventType("graph_updated"), agentdto.SSEEventGraphUpdated)
	assert.Equal(t, agentdto.SSEEventType("clarification"), agentdto.SSEEventClarification)
	assert.Equal(t, agentdto.SSEEventType("error"), agentdto.SSEEventError)
	assert.Equal(t, agentdto.SSEEventType("done"), agentdto.SSEEventDone)
}
