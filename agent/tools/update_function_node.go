package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// UpdateFunctionNode replaces the JavaScript handler code of a functionNode.
//
// Zen Engine executes functionNode content as a raw JS string, so the content
// field is a JSON-encoded string (not an object).
//
// Expected params:
//   - nodeName (string): name of the functionNode
//   - code (string): full JavaScript handler source
//
// The handler signature Zen Engine expects:
//
//	const handler = (input, { moment, env }) => { return { ... }; }
func UpdateFunctionNode(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, ok := params["nodeName"].(string)
	if !ok || nodeName == "" {
		return graph, fmt.Errorf("nodeName is required")
	}

	code, ok := params["code"].(string)
	if !ok || strings.TrimSpace(code) == "" {
		return graph, fmt.Errorf("code must be a non-empty JavaScript string")
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.FunctionNode)
	if err != nil {
		return graph, err
	}

	// functionNode content in Zen Engine is the raw JS string (JSON-encoded).
	encoded, err := json.Marshal(code)
	if err != nil {
		return graph, fmt.Errorf("failed to encode function code: %w", err)
	}
	node.Content = encoded

	return graph, nil
}
