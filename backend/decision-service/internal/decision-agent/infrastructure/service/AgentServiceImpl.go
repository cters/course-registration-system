package service

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	agentAdapter "gitlab.com/dacn9315724/course-registration-ddd/agent/adapter"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	agentPrompts "gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
)

type DecisionAgentServiceImpl struct {
	geminiAdapter  *agentAdapter.GeminiAdapter
	contextBuilder *agentPrompts.ContextBuilder
}

func NewDecisionAgentServiceImpl(
	ctx context.Context,
	apiKey string,
	modelName string,
) (*DecisionAgentServiceImpl, error) {
	adapter, err := agentAdapter.NewGeminiAdapter(ctx, apiKey, modelName)
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini adapter: %w", err)
	}

	return &DecisionAgentServiceImpl{
		geminiAdapter:  adapter,
		contextBuilder: agentPrompts.NewContextBuilder(),
	}, nil
}

func NewDecisionAgentServiceImplWithAdapter(
	adapter *agentAdapter.GeminiAdapter,
) (*DecisionAgentServiceImpl, error) {
	if adapter == nil {
		return nil, fmt.Errorf("gemini adapter is required")
	}
	return &DecisionAgentServiceImpl{
		geminiAdapter:  adapter,
		contextBuilder: agentPrompts.NewContextBuilder(),
	}, nil
}

// GenerateActions uses function calling to return structured actions
func (s *DecisionAgentServiceImpl) GenerateActions(
	ctx context.Context,
	currentGraph *agentAggregates.DecisionGraph,
	inputSchema string,
	userRequest string,
) ([]*genai.FunctionCall, error) {
	prompt := s.contextBuilder.BuildModifyGraphPrompt(currentGraph, inputSchema, userRequest)

	fmt.Printf("[AgentService] Prompt built: %d chars, %d nodes, %d edges\n",
		len(prompt), len(currentGraph.Nodes), len(currentGraph.Edges))

	actions, err := s.geminiAdapter.GenerateActions(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("function calling failed: %w", err)
	}

	return actions, nil
}

// GenerateActionsWithHistory supports multi-turn conversations
func (s *DecisionAgentServiceImpl) GenerateActionsWithHistory(
	ctx context.Context,
	currentGraph *agentAggregates.DecisionGraph,
	inputSchema string,
	history []*genai.Content,
) ([]*genai.FunctionCall, error) {
	graphContext := s.contextBuilder.BuildGraphContext(currentGraph, inputSchema)

	fmt.Printf("[AgentService] Graph context built: %d chars, %d nodes, %d edges, %d history turns\n",
		len(graphContext), len(currentGraph.Nodes), len(currentGraph.Edges), len(history))

	actions, err := s.geminiAdapter.GenerateActionsWithHistory(ctx, history, graphContext)
	if err != nil {
		return nil, fmt.Errorf("function calling with history failed: %w", err)
	}

	return actions, nil
}
