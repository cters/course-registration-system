package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/usecase"
)

type AgentServiceImpl struct {
	modifyGraphUC *usecase.ModifyGraphUseCase
}

func NewAgentServiceImpl(uc *usecase.ModifyGraphUseCase) *AgentServiceImpl {
	return &AgentServiceImpl{modifyGraphUC: uc}
}

func (s *AgentServiceImpl) Completion(ctx context.Context, cmd dto.ModifyGraphCommand) (*dto.ModifyGraphResult, error) {
	return s.modifyGraphUC.Execute(ctx, cmd)
}

func (s *AgentServiceImpl) CompletionStream(ctx context.Context, cmd dto.ModifyGraphCommand, events chan<- dto.SSEEvent) {
	s.modifyGraphUC.ExecuteStream(ctx, cmd, events)
}
