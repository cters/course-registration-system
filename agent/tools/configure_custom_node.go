package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// ConfigureCustomNode sets the kind and config of a customNode.
//
// In Zen Engine, a customNode delegates execution to a named Go handler
// registered on the Engine (via EngineConfig.CustomNodeHandler). The node's
// content is {"kind": "<handlerName>", "config": {...}}.
//
// Expected params:
//   - nodeName (string): name of the customNode
//   - kind (string): handler name registered in the Zen Engine config
//   - configJson (string): JSON object with handler-specific parameters
//     (supports Zen template expressions: "{{ field + 10 }}")
func ConfigureCustomNode(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, ok := params["nodeName"].(string)
	if !ok || nodeName == "" {
		return graph, fmt.Errorf("nodeName is required")
	}

	kind, ok := params["kind"].(string)
	if !ok || kind == "" {
		return graph, fmt.Errorf("kind is required")
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.CustomNode)
	if err != nil {
		return graph, err
	}

	config := make(map[string]interface{})
	if configJson, ok := params["configJson"].(string); ok && configJson != "" {
		if err := json.Unmarshal([]byte(configJson), &config); err != nil {
			return graph, fmt.Errorf("invalid configJson: %w", err)
		}
	}

	content := entities.CustomNodeContent{
		Kind:   kind,
		Config: config,
	}

	return graph, writeContentBack(node, &content)
}
