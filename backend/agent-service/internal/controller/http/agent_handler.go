package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	appService "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/usecase"
	controllerdto "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/controller/dto"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/ai"
	decisionClient "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/client/decision"
)

type AgentHandler struct {
	service appService.AgentService
}

func NewAgentHandler(service appService.AgentService) *AgentHandler {
	return &AgentHandler{service: service}
}

// Completion handles POST /chat/completion (non-streaming).
func (h *AgentHandler) Completion(ctx *gin.Context) {
	var req controllerdto.CompletionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reqCtx := decisionClient.ContextWithAuth(ctx.Request.Context(), ctx.GetHeader("Authorization"))
	cmd := req.ToCommand()

	result, err := h.service.Completion(reqCtx, cmd)
	if err != nil {
		ctx.JSON(mapError(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

// CompletionStream handles POST /chat/completion/stream (SSE).
func (h *AgentHandler) CompletionStream(ctx *gin.Context) {
	var req controllerdto.CompletionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no")
	ctx.Writer.WriteHeaderNow()

	flusher, ok := ctx.Writer.(http.Flusher)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
		return
	}

	// Derive a context with a hard timeout so the goroutine launched below is
	// always cancelled — either by client disconnect, server timeout, or handler
	// return.  defer cancel() guarantees cancellation regardless of exit path.
	reqCtx, cancel := context.WithTimeout(
		decisionClient.ContextWithAuth(ctx.Request.Context(), ctx.GetHeader("Authorization")),
		5*time.Minute,
	)
	defer cancel()

	cmd := req.ToCommand()
	events := make(chan dto.SSEEvent, 20)

	go h.service.CompletionStream(reqCtx, cmd, events)

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case event, ok := <-events:
			if !ok {
				return
			}
			fmt.Fprintf(ctx.Writer, "event: %s\ndata: %s\n\n", event.Type, event.JSON())
			flusher.Flush()
		case <-heartbeat.C:
			fmt.Fprint(ctx.Writer, ": heartbeat\n\n")
			flusher.Flush()
		case <-reqCtx.Done():
			if errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
				fmt.Fprintf(ctx.Writer, "event: error\ndata: {\"type\":\"error\",\"message\":\"stream timeout\"}\n\n")
				flusher.Flush()
			}
			return
		}
	}
}

func mapError(err error) int {
	var aiErr *aiTypes.Error
	if errors.As(err, &aiErr) {
		switch aiErr.Code {
		case aiTypes.ErrCodeTimeout, aiTypes.ErrCodeProviderUnavailable:
			return http.StatusBadGateway
		case aiTypes.ErrCodeNoFunctionCalls:
			return http.StatusUnprocessableEntity
		default:
			return http.StatusInternalServerError
		}
	}
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, usecase.ErrInvalidInput):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
