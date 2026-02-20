package service

import (
	"context"

	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
)

type DecisionAgentService interface {
	GenerateActions(ctx context.Context, currentGraph *aggregates.DecisionGraph, userRequest string) ([]*genai.FunctionCall, error)
	
	GenerateActionsWithHistory(ctx context.Context, currentGraph *aggregates.DecisionGraph, history []*genai.Content) ([]*genai.FunctionCall, error)
}