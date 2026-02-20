package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/usecase"
)

type AgentServiceImpl struct {
	modifyGraphUseCase *usecase.ModifyGraphUseCase
}

func NewAgentServiceImpl(uc *usecase.ModifyGraphUseCase) *AgentServiceImpl {
	return &AgentServiceImpl{
		modifyGraphUseCase: uc,
	}
}

// orchestrates: load decision → AI → execute → validate → persist.
func (s *AgentServiceImpl) Completion(ctx context.Context, cmd dto.ModifyGraphCommand) (*dto.ModifyGraphResult, error) {
	return s.modifyGraphUseCase.Execute(ctx, cmd)
}

// CompletionStream runs the pipeline and streams SSE events.
func (s *AgentServiceImpl) CompletionStream(ctx context.Context, cmd dto.ModifyGraphCommand, events chan<- dto.SSEEvent) {
	s.modifyGraphUseCase.ExecuteStream(ctx, cmd, events)
}
