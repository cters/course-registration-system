package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
)

type AgentService interface {
	// Completion runs the full pipeline synchronously and returns the final result.
	// load decision → AI function calling → execute actions → validate → persist.
	Completion(ctx context.Context, cmd dto.ModifyGraphCommand) (*dto.ModifyGraphResult, error)

	// CompletionStream runs the same pipeline but streams SSE events through a channel.
	// The channel is closed when the pipeline completes (success or error).
	CompletionStream(ctx context.Context, cmd dto.ModifyGraphCommand, events chan<- dto.SSEEvent)
}