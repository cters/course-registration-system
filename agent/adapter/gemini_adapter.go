package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
	"google.golang.org/api/option"
)

// GeminiAdapter wraps the Google Generative AI SDK for function-calling workflows.
// It knows nothing about HTTP, Gin, or backend services.
type GeminiAdapter struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewGeminiAdapter creates a configured GeminiAdapter.
// modelName and apiKey are injected by the caller — never read from env internally.
func NewGeminiAdapter(ctx context.Context, apiKey string, modelName string) (*GeminiAdapter, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}
	if modelName == "" {
		return nil, fmt.Errorf("model name is required")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	model := client.GenerativeModel(modelName)

	// Deterministic output settings
	model.SetTemperature(0)
	model.SetTopK(1)
	model.SetTopP(0.1)

	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(prompts.SystemInstruction)},
	}
	model.Tools = prompts.GetToolDefinitions()
	model.ToolConfig = &genai.ToolConfig{
		FunctionCallingConfig: &genai.FunctionCallingConfig{
			Mode: genai.FunctionCallingAny,
		},
	}

	return &GeminiAdapter{
		client: client,
		model:  model,
	}, nil
}

// GenerateActions sends a single-turn prompt and returns the AI's function calls.
func (g *GeminiAdapter) GenerateActions(
	ctx context.Context,
	prompt string,
) ([]*genai.FunctionCall, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 240*time.Second)
	defer cancel()

	log.Printf("[GeminiAdapter] Sending prompt (length: %d chars)", len(prompt))
	start := time.Now()

	resp, err := g.model.GenerateContent(timeoutCtx, genai.Text(prompt))
	log.Printf("[GeminiAdapter] Responded in %v", time.Since(start))

	if err != nil {
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("gemini API timeout after 240s: %w", err)
		}
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	return g.extractFunctionCalls(resp)
}

// GenerateActionsWithHistory sends a multi-turn chat request and returns function calls.
func (g *GeminiAdapter) GenerateActionsWithHistory(
	ctx context.Context,
	history []*genai.Content,
	userMessage string,
) ([]*genai.FunctionCall, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 240*time.Second)
	defer cancel()

	chatSession := g.model.StartChat()
	chatSession.History = history

	log.Printf("[GeminiAdapter] Sending message (history: %d turns, length: %d chars)", len(history), len(userMessage))
	start := time.Now()

	resp, err := chatSession.SendMessage(timeoutCtx, genai.Text(userMessage))
	log.Printf("[GeminiAdapter] Responded in %v", time.Since(start))

	if err != nil {
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("gemini API timeout after 240s: %w", err)
		}
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	return g.extractFunctionCalls(resp)
}

// extractFunctionCalls parses function calls from a GenerateContentResponse.
func (g *GeminiAdapter) extractFunctionCalls(resp *genai.GenerateContentResponse) ([]*genai.FunctionCall, error) {
	log.Printf("[GeminiAdapter] Response: %d candidates", len(resp.Candidates))
	if m := resp.UsageMetadata; m != nil {
		log.Printf("[GeminiAdapter] Tokens — prompt:%d output:%d cached:%d total:%d",
			m.PromptTokenCount, m.CandidatesTokenCount, m.CachedContentTokenCount, m.TotalTokenCount)
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates in response")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil {
		return nil, fmt.Errorf("empty content in candidate — response may have been blocked by safety filters")
	}

	var actions []*genai.FunctionCall
	for _, part := range candidate.Content.Parts {
		if funcCall, ok := part.(genai.FunctionCall); ok {
			fc := funcCall
			argsJSON, _ := json.MarshalIndent(fc.Args, "", "  ")
			log.Printf("[GeminiAdapter] Function call: %s\nArgs: %s", fc.Name, string(argsJSON))
			actions = append(actions, &fc)
		} else if txt, ok := part.(genai.Text); ok {
			log.Printf("[GeminiAdapter] WARNING: Received text instead of function call: %s", string(txt))
		}
	}

	if len(actions) == 0 {
		return nil, fmt.Errorf("no function calls in response")
	}

	return actions, nil
}

// Close releases the underlying gRPC connection.
func (g *GeminiAdapter) Close() {
	g.client.Close()
}

// ParseFunctionCall validates a function call's required parameters.
func ParseFunctionCall(action *genai.FunctionCall) error {
	if action.Args == nil {
		action.Args = map[string]interface{}{}
	}

	switch action.Name {
	case "add_node":
		return requireParams(action.Args, "name", "type")
	case "delete_node":
		return requireParams(action.Args, "nodeName")
	case "add_edge":
		return requireParams(action.Args, "sourceName", "targetName")
	case "delete_edge":
		return requireParams(action.Args, "sourceName", "targetName")
	case "configure_decision_table":
		return requireParams(action.Args, "nodeName", "inputs", "outputs")
	case "update_decision_table_rule":
		return requireParams(action.Args, "nodeName", "ruleId", "updatesJson")
	case "add_decision_table_rule":
		return requireParams(action.Args, "nodeName", "ruleJson")
	case "delete_decision_table_rule":
		return requireParams(action.Args, "nodeName", "ruleId")
	case "add_switch_case":
		return requireParams(action.Args, "nodeName")
	case "update_switch_case":
		return requireParams(action.Args, "nodeName", "caseId", "condition")
	case "remove_switch_case":
		return requireParams(action.Args, "nodeName", "caseId")
	case "update_expression":
		return requireParams(action.Args, "nodeName", "expressions")
	case "ask_user":
		return requireParams(action.Args, "question")
	case "validate_graph":
		return nil
	case "REFUSE":
		return requireParams(action.Args, "reason")
	default:
		return fmt.Errorf("unknown action: %s", action.Name)
	}
}

// ValidateAllActions validates a batch of function calls, returning all errors found.
func ValidateAllActions(actions []*genai.FunctionCall) []error {
	var errs []error
	for _, action := range actions {
		if err := ParseFunctionCall(action); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func requireParams(args map[string]interface{}, keys ...string) error {
	for _, key := range keys {
		if args[key] == nil {
			return fmt.Errorf("missing required parameter '%s'", key)
		}
	}
	return nil
}
