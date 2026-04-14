package service

import (
	"context"

	"github.com/google/generative-ai-go/genai"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
)

type DecisionAgentService interface {
	GenerateActions(ctx context.Context, currentGraph *agentAggregates.DecisionGraph, inputSchema string, userRequest string) ([]*genai.FunctionCall, error)

	GenerateActionsWithHistory(ctx context.Context, currentGraph *agentAggregates.DecisionGraph, inputSchema string, history []*genai.Content) ([]*genai.FunctionCall, error)
}
