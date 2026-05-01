package tools

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
)

// --- Resource limits (Sprint 1: ADV-07 hardening) ---

const (
	// MaxGraphNodes is the hard ceiling on total nodes per decision graph.
	// Refusing past this prevents runaway loops and cost-exhaustion attacks.
	MaxGraphNodes = 200

	// MaxNodeNameLength caps a single node name to a sane length.
	MaxNodeNameLength = 128
)

// --- Name sanitization (Sprint 1: ADV-02 hardening) ---

// sanitizeNodeName validates that a user-supplied node name is free of
// Unicode bidi-override, zero-width, and control characters that could be
// used for spoofing or injection attacks. It returns a RefusalError when
// the name is unsafe so the agent surfaces a clear refusal upstream.
func sanitizeNodeName(name string) error {
	if name == "" {
		return &RefusalError{
			Reason:     "node name cannot be empty",
			Suggestion: "provide a descriptive name (1-128 ASCII/printable characters)",
		}
	}
	if !utf8.ValidString(name) {
		return &RefusalError{
			Reason:     "node name contains invalid UTF-8",
			Suggestion: "use plain printable characters",
		}
	}
	if utf8.RuneCountInString(name) > MaxNodeNameLength {
		return &RefusalError{
			Reason:     fmt.Sprintf("node name exceeds %d characters", MaxNodeNameLength),
			Suggestion: "shorten the name",
		}
	}
	if strings.TrimSpace(name) != name {
		return &RefusalError{
			Reason:     "node name has leading or trailing whitespace",
			Suggestion: "trim whitespace from the name",
		}
	}
	for _, r := range name {
		if isUnsafeNameRune(r) {
			return &RefusalError{
				Reason: fmt.Sprintf(
					"node name contains a disallowed character (U+%04X). "+
						"Bidirectional override, zero-width, and control characters are blocked for security.",
					r,
				),
				Suggestion: "use only standard printable letters, digits, spaces, and basic punctuation",
			}
		}
	}
	return nil
}

func isUnsafeNameRune(r rune) bool {
	// Bidi overrides / isolates (RLO etc.).
	if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
		return true
	}
	// Zero-width / formatting characters.
	switch r {
	case 0x200B, 0x200C, 0x200D, 0x200E, 0x200F, 0xFEFF, 0x180E:
		return true
	}
	// Generic Unicode classes: control & format.
	if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) {
		return true
	}
	return false
}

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
	var config entities.TableConfig
	if len(node.Content) == 0 {
		return &config, nil
	}
	if err := json.Unmarshal(node.Content, &config); err != nil {
		return nil, fmt.Errorf("failed to parse table config: %w", err)
	}
	return &config, nil
}

func parseSwitchConfig(node *entities.Node) (*entities.SwitchConfig, error) {
	var config entities.SwitchConfig
	if len(node.Content) == 0 {
		return &config, nil
	}
	if err := json.Unmarshal(node.Content, &config); err != nil {
		return nil, fmt.Errorf("failed to parse switch config: %w", err)
	}
	return &config, nil
}

func parseExpressionConfig(node *entities.Node) (*entities.ExpressionConfig, error) {
	var config entities.ExpressionConfig
	if len(node.Content) == 0 {
		return &config, nil
	}
	if err := json.Unmarshal(node.Content, &config); err != nil {
		return nil, fmt.Errorf("failed to parse expression config: %w", err)
	}
	return &config, nil
}

// buildFieldToIDMap builds a field name → column ID mapping from a decision table node's content.
func buildFieldToIDMap(node *entities.Node) map[string]string {
	fieldToID := make(map[string]string)
	var contentMap map[string]interface{}
	if len(node.Content) == 0 {
		return fieldToID
	}
	if err := json.Unmarshal(node.Content, &contentMap); err != nil {
		return fieldToID
	}
	for _, key := range []string{"inputs", "outputs"} {
		if cols, ok := contentMap[key].([]interface{}); ok {
			for _, col := range cols {
				if m, ok := col.(map[string]interface{}); ok {
					if field, ok := m["field"].(string); ok {
						if id, ok := m["id"].(string); ok {
							fieldToID[field] = id
						}
					}
				}
			}
		}
	}
	return fieldToID
}

// writeContentBack serializes config back to node.Content (json.RawMessage).
func writeContentBack(node *entities.Node, config interface{}) error {
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	node.Content = data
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
