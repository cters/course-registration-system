package tools

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
)

// --- Node lookup helpers ---

func findNodeIDByName(graph *aggregates.DecisionGraph, name string) string {
	for id, node := range graph.Nodes {
		if node.Name == name {
			return id
		}
	}
	return ""
}

func findNodeByNameAndType(graph *aggregates.DecisionGraph, name string, expectedType entities.NodeType) (*entities.Node, error) {
	for _, node := range graph.Nodes {
		if node.Name == name {
			if node.Type != expectedType {
				return nil, fmt.Errorf("node %s is not a %s", name, nodeTypeDisplayName(expectedType))
			}
			return node, nil
		}
	}
	return nil, fmt.Errorf("node not found: %s", name)
}

func nodeTypeDisplayName(t entities.NodeType) string {
	switch t {
	case entities.DecisionTableNode:
		return "decision table"
	case entities.SwitchNode:
		return "switch node"
	case entities.ExpressionNode:
		return "expression node"
	default:
		return string(t)
	}
}

// --- UUID generation ---

func generateUUID() string {
	return uuid.New().String()
}

// --- Content parsing helpers ---

func parseTableConfig(node *entities.Node) (*entities.TableConfig, error) {
	data, err := json.Marshal(node.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal node content: %w", err)
	}
	var config entities.TableConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse table config: %w", err)
	}
	return &config, nil
}

func parseSwitchConfig(node *entities.Node) (*entities.SwitchConfig, error) {
	data, err := json.Marshal(node.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal node content: %w", err)
	}
	var config entities.SwitchConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse switch config: %w", err)
	}
	return &config, nil
}

func parseExpressionConfig(node *entities.Node) (*entities.ExpressionConfig, error) {
	data, err := json.Marshal(node.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal node content: %w", err)
	}
	var config entities.ExpressionConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse expression config: %w", err)
	}
	return &config, nil
}

// buildFieldToIDMap builds a field name → column ID mapping from a decision table node's content.
func buildFieldToIDMap(node *entities.Node) map[string]string {
	fieldToID := make(map[string]string)
	if inputs, ok := node.Content["inputs"].([]interface{}); ok {
		for _, inp := range inputs {
			if m, ok := inp.(map[string]interface{}); ok {
				if field, ok := m["field"].(string); ok {
					if id, ok := m["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}
	if outputs, ok := node.Content["outputs"].([]interface{}); ok {
		for _, out := range outputs {
			if m, ok := out.(map[string]interface{}); ok {
				if field, ok := m["field"].(string); ok {
					if id, ok := m["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}
	return fieldToID
}

// writeContentBack serializes config back to node.Content map
func writeContentBack(node *entities.Node, config interface{}) error {
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	var content map[string]interface{}
	if err := json.Unmarshal(data, &content); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}
	node.Content = content
	return nil
}

// --- Parameter extraction helpers ---

func getStringParam(params map[string]interface{}, key string) string {
	if val, ok := params[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getBoolParam(params map[string]interface{}, key string) bool {
	if val, ok := params[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func convertToStringSlice(val interface{}) []string {
	if arr, ok := val.([]interface{}); ok {
		result := make([]string, len(arr))
		for i, v := range arr {
			if str, ok := v.(string); ok {
				result[i] = str
			}
		}
		return result
	}
	return nil
}

// --- Custom error types ---

// AskUserError is returned when the AI needs clarification from the user.
type AskUserError struct {
	Question string
	Options  []string
	Context  string
}

func (e *AskUserError) Error() string {
	return fmt.Sprintf("clarification needed: %s", e.Question)
}

// RefusalError is returned when the AI refuses an invalid or unsafe request.
type RefusalError struct {
	Reason     string
	Suggestion string
}

func (e *RefusalError) Error() string {
	return fmt.Sprintf("request refused: %s", e.Reason)
}

// ValidationError is returned when graph validation fails.
type ValidationError struct {
	Result *prompts.ValidationResult
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Result.Errors)
}
