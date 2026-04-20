package http

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/service"
	controllerdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/controller/dto"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/ai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

type AgentHandler struct {
	service service.AgentService
}

func NewAgentHandler(service service.AgentService) *AgentHandler {
	return &AgentHandler{
		service: service,
	}
}

// Completion godoc
// @Summary Chat completion
// @Description Modify a decision graph via natural language. The AI agent interprets the request,
// @Description generates function calls, executes them on the graph, validates, and persists.
// @Tags Chat
// @Accept json
// @Produce json
// @Param body body object true "Completion Request"
// @Success 200 {object} response.APIResponse "Successful graph modification or clarification"
// @Failure 400 {object} response.APIResponse "Invalid request (bad JSON, missing fields, invalid decision_id)"
// @Failure 404 {object} response.APIResponse "Decision not found"
// @Failure 409 {object} response.APIResponse "Graph validation failed"
// @Failure 502 {object} response.APIResponse "AI service error"
// @Failure 500 {object} response.APIResponse "Internal server error"
// @Router /agent/completion [post]
func (h *AgentHandler) Completion(ctx *gin.Context) (interface{}, error) {
	var req controllerdto.CompletionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	// Map controller DTO → application command (all fields forwarded)
	cmd := req.ToCommand()

	result, err := h.service.Completion(ctx.Request.Context(), cmd)
	if err != nil {
		return nil, mapApplicationError(err)
	}

	return result, nil
}

// CompletionStream godoc
// @Summary Chat completion (SSE stream)
// @Description Modify a decision graph via natural language, streaming progress events via SSE.
// @Tags Chat
// @Accept json
// @Produce text/event-stream
// @Param body body object true "Completion Request"
// @Success 200 {string} string "SSE event stream"
// @Failure 400 {object} response.APIResponse "Invalid request"
// @Router /chat/completion/stream [post]
func (h *AgentHandler) CompletionStream(ctx *gin.Context) {
	var req controllerdto.CompletionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.APIResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
		return
	}

	// SSE headers
	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no") // disable nginx buffering
	ctx.Writer.WriteHeaderNow()

	flusher, ok := ctx.Writer.(http.Flusher)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, response.APIResponse{
			Status:  http.StatusInternalServerError,
			Message: "Streaming not supported",
		})
		return
	}

	cmd := req.ToCommand()
	events := make(chan dto.SSEEvent, 20) // buffered to avoid blocking the pipeline

	// Run pipeline in background goroutine
	go h.service.CompletionStream(ctx.Request.Context(), cmd, events)

	// Heartbeat ticker (every 15s to keep connection alive)
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	// Stream timeout (5 minutes max)
	timeout := time.After(5 * time.Minute)

	for {
		select {
		case event, ok := <-events:
			if !ok {
				// Channel closed — pipeline finished
				return
			}
			// Write SSE formatted event
			fmt.Fprintf(ctx.Writer, "event: %s\ndata: %s\n\n", event.Type, event.JSON())
			flusher.Flush()

		case <-heartbeat.C:
			// Keep-alive comment
			fmt.Fprint(ctx.Writer, ": heartbeat\n\n")
			flusher.Flush()

		case <-timeout:
			fmt.Fprintf(ctx.Writer, "event: error\ndata: {\"type\":\"error\",\"message\":\"stream timeout\"}\n\n")
			flusher.Flush()
			return

		case <-ctx.Request.Context().Done():
			// Client disconnected
			return
		}
	}
}

// mapApplicationError translates domain/application errors into appropriate HTTP status codes.
// AI provider failures are matched by typed ai.Error code; domain errors fall back to string matching.
// Internal details (DB connection strings, stack traces) are never exposed to the client.
func mapApplicationError(err error) error {
	// --- Typed AI provider errors (Phase 3: stable code-based mapping) ---
	var aiErr *aiTypes.Error
	if errors.As(err, &aiErr) {
		switch aiErr.Code {
		case aiTypes.ErrCodeTimeout, aiTypes.ErrCodeProviderUnavailable:
			return response.NewAPIError(http.StatusBadGateway, "AI service unavailable", nil)
		case aiTypes.ErrCodeInvalidToolCall, aiTypes.ErrCodeNoFunctionCalls:
			return response.NewAPIError(http.StatusBadGateway, "AI service returned invalid response", nil)
		default:
			return response.NewAPIError(http.StatusBadGateway, "AI service error", nil)
		}
	}

	// --- Domain / application errors (string-based, stable message contract) ---
	msg := err.Error()
	switch {
	case strings.Contains(msg, "decision not found"):
		return response.NewAPIError(http.StatusNotFound, "Decision not found", nil)
	case strings.Contains(msg, "invalid decision id"),
		strings.Contains(msg, "failed to parse decision payload"),
		strings.Contains(msg, "invalid user message"):
		return response.NewAPIError(http.StatusBadRequest, "Invalid request parameters", nil)
	case strings.Contains(msg, "graph validation failed"):
		return response.NewAPIError(http.StatusConflict, "Graph validation failed", nil)
	case strings.Contains(msg, "ai action generation failed"),
		strings.Contains(msg, "function calling failed"):
		return response.NewAPIError(http.StatusBadGateway, "AI service unavailable", nil)
	default:
		return response.NewAPIError(http.StatusInternalServerError, "Internal server error", nil)
	}
}