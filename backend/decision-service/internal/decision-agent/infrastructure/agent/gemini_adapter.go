package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
	"google.golang.org/api/option"
)

type GeminiAdapter struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

func NewGeminiAdapter(ctx context.Context, apiKey string, modelName string) (*GeminiAdapter, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	model := client.GenerativeModel(modelName)
	
	// Configure AI behavior
	model.SetTemperature(0) // Deterministic output
	model.SetTopK(1)        // Most likely token
	model.SetTopP(0.1)      // Low diversity
	
	// Set system instruction
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(prompts.SystemInstruction)},
	}
	
	// Configure function calling tools
	model.Tools = prompts.GetToolDefinitions()
	
	// Force function calling mode
	model.ToolConfig = &genai.ToolConfig{
		FunctionCallingConfig: &genai.FunctionCallingConfig{
			Mode: genai.FunctionCallingAny, // Require function calls
		},
	}

	return &GeminiAdapter{
		client: client,
		model:  model,
	}, nil
}

func (g *GeminiAdapter) GenerateActions(
	ctx context.Context,
	prompt string,
) ([]*genai.FunctionCall, error) {
	// Add timeout to prevent hanging (increased to 240s for complex requests)
	timeoutCtx, cancel := context.WithTimeout(ctx, 240*time.Second)
	defer cancel()
	
	log.Printf("[GeminiAdapter] Sending prompt to Gemini API (length: %d chars)", len(prompt))
	startTime := time.Now()
	
	resp, err := g.model.GenerateContent(timeoutCtx, genai.Text(prompt))
	
	duration := time.Since(startTime)
	log.Printf("[GeminiAdapter] Gemini API responded in %v", duration)
	
	if err != nil {
		log.Printf("[GeminiAdapter] ERROR: GenerateContent failed: %v", err)
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("gemini API timeout after 240s: %w", err)
		}
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	// DEBUG: Log raw response structure
	log.Printf("[GeminiAdapter] Response: %d candidates, PromptFeedback=%+v", len(resp.Candidates), resp.PromptFeedback)

	if len(resp.Candidates) == 0 {
		log.Printf("[GeminiAdapter] ERROR: No candidates in response")
		return nil, fmt.Errorf("no candidates in response")
	}

	candidate := resp.Candidates[0]
	log.Printf("[GeminiAdapter] Candidate received: FinishReason=%v, SafetyRatings=%d, Content!=nil:%v", 
		candidate.FinishReason, len(candidate.SafetyRatings), candidate.Content != nil)
	
	if candidate.Content == nil {
		log.Printf("[GeminiAdapter] WARNING: Candidate content is nil, possible safety filter or empty response")
		return nil, fmt.Errorf("empty content in candidate - response may have been blocked by safety filters")
	}
	
	log.Printf("[GeminiAdapter] Content has %d parts", len(candidate.Content.Parts))

	// Extract function calls from response
	actions := []*genai.FunctionCall{}
	
	for _, part := range candidate.Content.Parts {
		if funcCall, ok := part.(genai.FunctionCall); ok {
			// Create a copy to avoid reference issues
			fc := funcCall
			
			// DEBUG: Log function call details
			argsJSON, _ := json.MarshalIndent(fc.Args, "", "  ")
			log.Printf("[GeminiAdapter] Function call received: %s\nArgs: %s", fc.Name, string(argsJSON))
			
			actions = append(actions, &fc)
		} else if txt, ok := part.(genai.Text); ok {
			log.Printf("[GeminiAdapter] WARNING: Received text instead of function call: %s", string(txt))
		} else {
			log.Printf("[GeminiAdapter] WARNING: Unknown part type: %T", part)
		}
	}
	
	if len(actions) == 0 {
		log.Printf("[GeminiAdapter] ERROR: No function calls found. Candidate has %d parts", len(candidate.Content.Parts))
		return nil, fmt.Errorf("no function calls in response")
	}
	
	return actions, nil
}

// GenerateActionsWithHistory supports multi-turn conversations
func (g *GeminiAdapter) GenerateActionsWithHistory(
	ctx context.Context,
	history []*genai.Content,
	userMessage string,
) ([]*genai.FunctionCall, error) {
	// Add timeout to prevent hanging (increased to 240s for complex requests)
	timeoutCtx, cancel := context.WithTimeout(ctx, 240*time.Second)
	defer cancel()
	
	chatSession := g.model.StartChat()
	chatSession.History = history
	
	log.Printf("[GeminiAdapter] Sending message to Gemini API (history: %d turns, message length: %d chars)", len(history), len(userMessage))
	startTime := time.Now()
	
	resp, err := chatSession.SendMessage(timeoutCtx, genai.Text(userMessage))
	
	duration := time.Since(startTime)
	log.Printf("[GeminiAdapter] Gemini API responded in %v", duration)
	
	if err != nil {
		log.Printf("[GeminiAdapter] ERROR: SendMessage failed: %v", err)
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("gemini API timeout after 240s: %w", err)
		}
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	
	// DEBUG: Log raw response structure
	log.Printf("[GeminiAdapter] Response: %d candidates, PromptFeedback=%+v", len(resp.Candidates), resp.PromptFeedback)
	
	if len(resp.Candidates) == 0 {
		log.Printf("[GeminiAdapter] ERROR: No candidates in response (with history)")
		return nil, fmt.Errorf("no candidates in response")
	}
	
	candidate := resp.Candidates[0]
	log.Printf("[GeminiAdapter] Candidate received (with history): FinishReason=%v, SafetyRatings=%d, Content!=nil:%v", 
		candidate.FinishReason, len(candidate.SafetyRatings), candidate.Content != nil)
	
	if candidate.Content == nil {
		log.Printf("[GeminiAdapter] WARNING: Candidate content is nil, possible safety filter or empty response")
		return nil, fmt.Errorf("empty content in candidate - response may have been blocked by safety filters")
	}
	
	log.Printf("[GeminiAdapter] Content has %d parts (with history)", len(candidate.Content.Parts))
	
	actions := []*genai.FunctionCall{}
	
	for _, part := range candidate.Content.Parts {
		if funcCall, ok := part.(genai.FunctionCall); ok {
			// Create a copy to avoid reference issues
			fc := funcCall
			
			// DEBUG: Log function call details
			argsJSON, _ := json.MarshalIndent(fc.Args, "", "  ")
			log.Printf("[GeminiAdapter] Function call received: %s\nArgs: %s", fc.Name, string(argsJSON))
			
			actions = append(actions, &fc)
		} else if txt, ok := part.(genai.Text); ok {
			log.Printf("[GeminiAdapter] WARNING: Received text instead of function call: %s", string(txt))
		} else {
			log.Printf("[GeminiAdapter] WARNING: Unknown part type: %T", part)
		}
	}
	
	if len(actions) == 0 {
		log.Printf("[GeminiAdapter] ERROR: No function calls found. Candidate has %d parts", len(candidate.Content.Parts))
		return nil, fmt.Errorf("no function calls in response")
	}
	
	return actions, nil
}

// allowedNodeTypes defines valid node types for add_node validation.
var allowedNodeTypes = map[string]bool{
	"inputNode":         true,
	"outputNode":        true,
	"switchNode":        true,
	"expressionNode":    true,
	"decisionTableNode": true,
}

func ParseFunctionCall(action *genai.FunctionCall) error {
	if action.Args == nil {
		action.Args = map[string]interface{}{}
	}

	switch action.Name {
	// === Graph Structure ===
	case "add_node":
		if err := requireParams(action.Args, "name", "type"); err != nil {
			return fmt.Errorf("add_node: %w", err)
		}
		if nodeType, ok := action.Args["type"].(string); ok {
			if !allowedNodeTypes[nodeType] {
				return fmt.Errorf("add_node: invalid node type '%s'", nodeType)
			}
		}

	case "delete_node":
		if err := requireParams(action.Args, "nodeName"); err != nil {
			return fmt.Errorf("delete_node: %w", err)
		}

	case "add_edge":
		if err := requireParams(action.Args, "sourceName", "targetName"); err != nil {
			return fmt.Errorf("add_edge: %w", err)
		}

	case "delete_edge":
		if err := requireParams(action.Args, "sourceName", "targetName"); err != nil {
			return fmt.Errorf("delete_edge: %w", err)
		}

	// === Decision Table ===
	case "configure_decision_table":
		if err := requireParams(action.Args, "nodeName", "inputs", "outputs"); err != nil {
			return fmt.Errorf("configure_decision_table: %w", err)
		}

	case "update_decision_table_rule":
		if err := requireParams(action.Args, "nodeName", "ruleId", "updatesJson"); err != nil {
			return fmt.Errorf("update_decision_table_rule: %w", err)
		}

	case "add_decision_table_rule":
		if err := requireParams(action.Args, "nodeName", "ruleJson"); err != nil {
			return fmt.Errorf("add_decision_table_rule: %w", err)
		}

	case "delete_decision_table_rule":
		if err := requireParams(action.Args, "nodeName", "ruleId"); err != nil {
			return fmt.Errorf("delete_decision_table_rule: %w", err)
		}

	// === Switch Node ===
	case "add_switch_case":
		if err := requireParams(action.Args, "nodeName"); err != nil {
			return fmt.Errorf("add_switch_case: %w", err)
		}

	case "update_switch_case":
		if err := requireParams(action.Args, "nodeName", "caseId", "condition"); err != nil {
			return fmt.Errorf("update_switch_case: %w", err)
		}

	case "remove_switch_case":
		if err := requireParams(action.Args, "nodeName", "caseId"); err != nil {
			return fmt.Errorf("remove_switch_case: %w", err)
		}

	// === Expression ===
	case "update_expression":
		if err := requireParams(action.Args, "nodeName", "expressions"); err != nil {
			return fmt.Errorf("update_expression: %w", err)
		}

	// === Meta ===
	case "ask_user":
		if err := requireParams(action.Args, "question"); err != nil {
			return fmt.Errorf("ask_user: %w", err)
		}

	case "validate_graph":
		// No required params

	case "REFUSE":
		if err := requireParams(action.Args, "reason"); err != nil {
			return fmt.Errorf("REFUSE: %w", err)
		}

	default:
		return fmt.Errorf("unknown action: %s", action.Name)
	}

	return nil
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

// requireParams checks that all named keys exist and are non-nil in the args map.
func requireParams(args map[string]interface{}, keys ...string) error {
	for _, key := range keys {
		if args[key] == nil {
			return fmt.Errorf("missing required parameter '%s'", key)
		}
	}
	return nil
}

// FormatActionsAsJSON converts actions to JSON for logging/debugging
func FormatActionsAsJSON(actions []*genai.FunctionCall) (string, error) {
	jsonBytes, err := json.MarshalIndent(actions, "", "  ")
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}

func (g *GeminiAdapter) Close() {
	g.client.Close()
}