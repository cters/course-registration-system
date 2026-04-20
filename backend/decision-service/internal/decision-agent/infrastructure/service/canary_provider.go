package service

import (
	"context"
	"math/rand/v2"

	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/ai"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
	"go.uber.org/zap"
)

// CanaryAIProvider routes a configurable fraction of traffic to a secondary provider
// while keeping the primary provider as default. Roll back instantly via AI_PROVIDER config.
// This implements domainService.DecisionAgentService.
type CanaryAIProvider struct {
	primary domainService.DecisionAgentService
	canary  domainService.DecisionAgentService
	weight  float64 // 0.0–1.0; fraction sent to canary
	logger  *zap.Logger
}

func NewCanaryAIProvider(
	primary domainService.DecisionAgentService,
	canary domainService.DecisionAgentService,
	weight float64,
	logger *zap.Logger,
) *CanaryAIProvider {
	return &CanaryAIProvider{primary: primary, canary: canary, weight: weight, logger: logger}
}

func (c *CanaryAIProvider) GenerateActions(
	ctx context.Context,
	graph *agentAggregates.DecisionGraph,
	inputSchema string,
	userRequest string,
) ([]aiTypes.ToolCall, error) {
	if rand.Float64() < c.weight {
		c.logger.Info("canary: routing to canary provider")
		return c.canary.GenerateActions(ctx, graph, inputSchema, userRequest)
	}
	return c.primary.GenerateActions(ctx, graph, inputSchema, userRequest)
}

func (c *CanaryAIProvider) GenerateActionsWithHistory(
	ctx context.Context,
	graph *agentAggregates.DecisionGraph,
	inputSchema string,
	history []aiTypes.ChatMessage,
) ([]aiTypes.ToolCall, error) {
	if rand.Float64() < c.weight {
		c.logger.Info("canary: routing to canary provider (with history)")
		return c.canary.GenerateActionsWithHistory(ctx, graph, inputSchema, history)
	}
	return c.primary.GenerateActionsWithHistory(ctx, graph, inputSchema, history)
}
