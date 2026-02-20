package service

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	agent "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
)

type DecisionAgentServiceImpl struct {
	geminiAdapter  *agent.GeminiAdapter
	contextBuilder *prompts.ContextBuilder
}

func NewDecisionAgentServiceImpl(
	ctx context.Context,
	apiKey string,
	contextBuilder *prompts.ContextBuilder,
	modelName string,
) (*DecisionAgentServiceImpl, error) {
	adapter, err := agent.NewGeminiAdapter(ctx, apiKey, modelName)
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini adapter: %w", err)
	}
	
	return &DecisionAgentServiceImpl{
		geminiAdapter:  adapter,
		contextBuilder: contextBuilder,
	}, nil
}

func NewDecisionAgentServiceImplWithAdapter(
	adapter *agent.GeminiAdapter,
	contextBuilder *prompts.ContextBuilder,
) (*DecisionAgentServiceImpl, error) {
	if adapter == nil {
		return nil, fmt.Errorf("gemini adapter is required")
	}
	return &DecisionAgentServiceImpl{
		geminiAdapter:  adapter,
		contextBuilder: contextBuilder,
	}, nil
}

// GenerateActions uses function calling to return structured actions
func (s *DecisionAgentServiceImpl) GenerateActions(
	ctx context.Context,
	currentGraph *aggregates.DecisionGraph,
	userRequest string,
) ([]*genai.FunctionCall, error) {
	// Build prompt context
	prompt := s.contextBuilder.BuildModifyGraphPrompt(currentGraph, userRequest)

	fmt.Printf("[AgentService] Prompt built: %d chars, %d nodes, %d edges\n", 
		len(prompt), len(currentGraph.Nodes), len(currentGraph.Edges))
	fmt.Printf("[AgentService] Full prompt:\n%s\n", prompt)  // DEBUG: Show full prompt

	// Call Gemini with function calling
	actions, err := s.geminiAdapter.GenerateActions(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("function calling failed: %w", err)
	}

	return actions, nil
}

// GenerateActionsWithHistory supports multi-turn conversations
func (s *DecisionAgentServiceImpl) GenerateActionsWithHistory(
	ctx context.Context,
	currentGraph *aggregates.DecisionGraph,
	history []*genai.Content,
) ([]*genai.FunctionCall, error) {
	// Build context from current graph
	graphContext := s.contextBuilder.BuildGraphContext(currentGraph)

	fmt.Printf("[AgentService] Graph context built: %d chars, %d nodes, %d edges, %d history turns\n",
		len(graphContext), len(currentGraph.Nodes), len(currentGraph.Edges), len(history))

	// Call Gemini with conversation history
	actions, err := s.geminiAdapter.GenerateActionsWithHistory(ctx, history, graphContext)
	if err != nil {
		return nil, fmt.Errorf("function calling with history failed: %w", err)
	}

	return actions, nil
}