package engine

import (
	"context"
	"encoding/json"
	"fmt"

	zen "github.com/gorules/zen-go"
)

// ============================================================================
// Zen Engine Executor - Gorules Decision Engine
// Implements the ZenEngineExecutor port interface
// ============================================================================

// ZenEngineExecutor executes decisions using the Zen Engine (Gorules)
// Implements port.ZenEngineExecutor interface
type ZenEngineExecutor struct {
	engine zen.Engine
}

// ExecutionInput is the input data for a decision execution
type ExecutionInput map[string]interface{}

// ExecutionOutput is the output result from a decision execution
type ExecutionOutput struct {
	Result map[string]interface{} `json:"result"`
	Error  string                 `json:"error,omitempty"`
}

// NewZenEngineExecutor creates a new Zen Engine executor
func NewZenEngineExecutor() *ZenEngineExecutor {
	return &ZenEngineExecutor{
		engine: zen.NewEngine(zen.EngineConfig{}),
	}
}

// ExecuteDecision executes a decision using the provided payload and input
// Parameters:
//   - ctx: Context for cancellation
//   - payload: The decision definition as bytes (JSON format for Zen Engine)
//   - input: The input data for the decision
//
// Returns:
//   - ExecutionOutput with result or error
func (z *ZenEngineExecutor) ExecuteDecision(ctx context.Context, payload []byte, input ExecutionInput) (*ExecutionOutput, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("payload cannot be empty")
	}

	if input == nil {
		input = make(ExecutionInput)
	}

	// Create a decision from the payload
	decision, err := z.engine.CreateDecision(payload)
	if err != nil {
		return &ExecutionOutput{
			Error: fmt.Sprintf("failed to load decision definition: %v", err),
		}, nil
	}
	defer decision.Dispose()

	// Execute the decision with the provided input
	response, err := decision.Evaluate(input)
	if err != nil {
		return &ExecutionOutput{
			Error: fmt.Sprintf("decision execution failed: %v", err),
		}, nil
	}

	// Extract result data from json.RawMessage
	output := &ExecutionOutput{
		Result: make(map[string]interface{}),
	}

	// Unmarshal the Result from json.RawMessage
	if len(response.Result) > 0 {
		var result map[string]interface{}
		if err := json.Unmarshal(response.Result, &result); err != nil {
			output.Error = fmt.Sprintf("failed to parse result: %v", err)
			return output, nil
		}

		// Extract only output fields (fields that don't match input)
		// Zen Engine returns the full context including inputs
		for key, value := range result {
			// Skip input fields - only include fields not in the original input
			if _, isInput := input[key]; !isInput {
				output.Result[key] = value
			}
		}

		// If no output fields found, return the entire result
		// (this handles cases where output field names overlap with input names)
		if len(output.Result) == 0 {
			output.Result = result
		}
	}

	return output, nil
}

// ValidatePayload validates a decision payload without executing it
// Parameters:
//   - payload: The decision definition as bytes
//
// Returns:
//   - error if validation fails, nil if valid
func (z *ZenEngineExecutor) ValidatePayload(payload []byte) error {
	if len(payload) == 0 {
		return fmt.Errorf("payload cannot be empty")
	}

	// Try to create a decision from the payload
	decision, err := z.engine.CreateDecision(payload)
	if err != nil {
		return err
	}
	defer decision.Dispose()

	return nil
}

// GetDecisionMetadata extracts metadata from the decision payload
// Parameters:
//   - payload: The decision definition as bytes
//
// Returns:
//   - map of metadata or error
func (z *ZenEngineExecutor) GetDecisionMetadata(payload []byte) (map[string]interface{}, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("payload cannot be empty")
	}

	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("failed to parse payload: %v", err)
	}

	metadata := make(map[string]interface{})

	// Extract common metadata fields from Zen Engine format
	if name, ok := data["name"].(string); ok {
		metadata["name"] = name
	}

	if description, ok := data["description"].(string); ok {
		metadata["description"] = description
	}

	if source, ok := data["source"].(map[string]interface{}); ok {
		metadata["source"] = source
	}

	return metadata, nil
}
