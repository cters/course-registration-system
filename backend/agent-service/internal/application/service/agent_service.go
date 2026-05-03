package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"
)

// AgentService is the inbound port for the controller layer.
type AgentService interface {
	Completion(ctx context.Context, cmd dto.ModifyGraphCommand) (*dto.ModifyGraphResult, error)
	CompletionStream(ctx context.Context, cmd dto.ModifyGraphCommand, events chan<- dto.SSEEvent)
}
