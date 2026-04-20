// Package agent provides the pure AI logic for the Decision Graph system.
//
// It is deliberately transport-agnostic: no HTTP, no Gin, no database access.
// The caller (backend service, CLI, gRPC server, etc.) is responsible for:
//   - Passing the AI adapter (GeminiAdapter)
//   - Resolving the graph from storage
//   - Passing the input schema string to the context builder
//   - Persisting the modified graph after execution
//
// Dependency direction: backend/ → agent/   (agent/ NEVER imports backend/)
package agent

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/adapter"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/tools"
)

// DecisionGraphAgent orchestrates AI-driven graph modifications.
// It does not own sessions, databases, or HTTP connections.
type DecisionGraphAgent struct {
	gemini         *adapter.GeminiAdapter
	contextBuilder *prompts.ContextBuilder
}

// NewDecisionGraphAgent creates a fully configured agent.
// Dependencies are injected — never read from global state or env vars internally.
func NewDecisionGraphAgent(geminiAdapter *adapter.GeminiAdapter) (*DecisionGraphAgent, error) {
	if geminiAdapter == nil {
		return nil, fmt.Errorf("gemini adapter is required")
	}
	return &DecisionGraphAgent{
		gemini:         geminiAdapter,
		contextBuilder: prompts.NewContextBuilder(),
	}, nil
}

// GenerateAndExecuteActions is the main entry point for a single-turn graph modification.
// It calls the AI, executes the returned function calls on the graph, and returns the result.
// inputSchema is passed by the caller (fetched from the database by the backend service).
func (a *DecisionGraphAgent) GenerateAndExecuteActions(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	inputSchema string,
	userRequest string,
) (*aggregates.DecisionGraph, []*genai.FunctionCall, error) {
	prompt := a.contextBuilder.BuildModifyGraphPrompt(graph, inputSchema, userRequest)

	actions, err := a.gemini.GenerateActions(ctx, prompt)
	if err != nil {
		return nil, nil, fmt.Errorf("ai action generation failed: %w", err)
	}

	modifiedGraph, err := a.executeActions(ctx, graph, actions)
	if err != nil {
		return nil, actions, err
	}

	return modifiedGraph, actions, nil
}

// GenerateAndExecuteActionsWithHistory handles multi-turn conversations.
func (a *DecisionGraphAgent) GenerateAndExecuteActionsWithHistory(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	inputSchema string,
	history []*genai.Content,
) (*aggregates.DecisionGraph, []*genai.FunctionCall, error) {
	graphContext := a.contextBuilder.BuildGraphContext(graph, inputSchema)

	actions, err := a.gemini.GenerateActionsWithHistory(ctx, history, graphContext)
	if err != nil {
		return nil, nil, fmt.Errorf("ai action generation failed: %w", err)
	}

	modifiedGraph, err := a.executeActions(ctx, graph, actions)
	if err != nil {
		return nil, actions, err
	}

	return modifiedGraph, actions, nil
}

// executeActions applies a list of AI-generated function calls to the graph sequentially.
func (a *DecisionGraphAgent) executeActions(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	actions []*genai.FunctionCall,
) (*aggregates.DecisionGraph, error) {
	current := graph
	for _, fc := range actions {
		actionResp := &prompts.ActionResponse{
			Action:     fc.Name,
			Parameters: fc.Args,
		}
		result, err := tools.ExecuteAction(ctx, current, actionResp)
		if err != nil {
			return current, err
		}
		current = result
	}
	return current, nil
}
