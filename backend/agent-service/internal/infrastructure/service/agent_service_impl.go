package geminisvc

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/generative-ai-go/genai"
	agentAdapter "gitlab.com/dacn9315724/course-registration-ddd/agent/adapter"
	agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	agentPrompts "gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/ai"
	"go.uber.org/zap"
)

const providerGemini = "gemini"

type DecisionAgentServiceImpl struct {
	geminiAdapter  *agentAdapter.GeminiAdapter
	contextBuilder *agentPrompts.ContextBuilder
	logger         *zap.Logger
}

func NewDecisionAgentServiceImpl(adapter *agentAdapter.GeminiAdapter, logger *zap.Logger) (*DecisionAgentServiceImpl, error) {
	if adapter == nil {
		return nil, fmt.Errorf("gemini adapter is required")
	}
	return &DecisionAgentServiceImpl{
		geminiAdapter:  adapter,
		contextBuilder: agentPrompts.NewContextBuilder(),
		logger:         logger,
	}, nil
}

func (s *DecisionAgentServiceImpl) GenerateActions(
	ctx context.Context,
	currentGraph *agentAggregates.DecisionGraph,
	inputSchema string,
	userRequest string,
) ([]aiTypes.ToolCall, error) {
	prompt := s.contextBuilder.BuildModifyGraphPrompt(currentGraph, inputSchema, userRequest)
	genaiCalls, err := s.geminiAdapter.GenerateActions(ctx, prompt)
	if err != nil {
		return nil, wrapGeminiError(err)
	}
	return toToolCalls(genaiCalls), nil
}

func (s *DecisionAgentServiceImpl) GenerateActionsWithHistory(
	ctx context.Context,
	currentGraph *agentAggregates.DecisionGraph,
	inputSchema string,
	history []aiTypes.ChatMessage,
) ([]aiTypes.ToolCall, error) {
	graphContext := s.contextBuilder.BuildGraphContext(currentGraph, inputSchema)
	genaiHistory := toGenaiContents(history)
	genaiCalls, err := s.geminiAdapter.GenerateActionsWithHistory(ctx, genaiHistory, graphContext)
	if err != nil {
		return nil, wrapGeminiError(err)
	}
	return toToolCalls(genaiCalls), nil
}

func wrapGeminiError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()

	var code aiTypes.ErrorCode
	var retryable bool

	switch {
	case errors.Is(err, context.DeadlineExceeded),
		strings.Contains(msg, "timeout"):
		code = aiTypes.ErrCodeTimeout
		retryable = true
	case strings.Contains(msg, "no function calls"): // SDK-level sentinel from agent/adapter
		code = aiTypes.ErrCodeNoFunctionCalls
	case strings.Contains(msg, "unavailable"),
		strings.Contains(msg, "UNAVAILABLE"),
		strings.Contains(msg, "connection refused"):
		code = aiTypes.ErrCodeProviderUnavailable
		retryable = true
	default:
		code = aiTypes.ErrCodeUnknown
	}

	return &aiTypes.Error{Code: code, Provider: providerGemini, Message: "AI provider error", Retryable: retryable, Cause: err}
}

func toToolCalls(calls []*genai.FunctionCall) []aiTypes.ToolCall {
	result := make([]aiTypes.ToolCall, len(calls))
	for i, c := range calls {
		args := make(map[string]interface{}, len(c.Args))
		for k, v := range c.Args {
			args[k] = v
		}
		result[i] = aiTypes.ToolCall{Name: c.Name, Args: args}
	}
	return result
}

func toGenaiContents(history []aiTypes.ChatMessage) []*genai.Content {
	result := make([]*genai.Content, len(history))
	for i, m := range history {
		result[i] = &genai.Content{Role: m.Role, Parts: []genai.Part{genai.Text(m.Content)}}
	}
	return result
}
