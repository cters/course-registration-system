package service

import (
	"context"

	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/ai"
)

// DecisionAgentService is the provider-agnostic port for AI action generation.
// Implementations live in infrastructure/service and handle SDK-specific conversion.
type DecisionAgentService interface {
	GenerateActions(
		ctx context.Context,
		currentGraph *agentAggregates.DecisionGraph,
		inputSchema string,
		userRequest string,
	) ([]aiTypes.ToolCall, error)

	GenerateActionsWithHistory(
		ctx context.Context,
		currentGraph *agentAggregates.DecisionGraph,
		inputSchema string,
		history []aiTypes.ChatMessage,
	) ([]aiTypes.ToolCall, error)
}
