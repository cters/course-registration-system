package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// DeleteExpression removes a single expression by key from an expressionNode.
//
// Expected params:
//   - nodeName (string): name of the expressionNode
//   - key (string): output variable name to remove
func DeleteExpression(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, ok := params["nodeName"].(string)
	if !ok || nodeName == "" {
		return graph, fmt.Errorf("nodeName is required")
	}

	key, ok := params["key"].(string)
	if !ok || key == "" {
		return graph, fmt.Errorf("key is required")
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.ExpressionNode)
	if err != nil {
		return graph, err
	}

	config, err := parseExpressionConfig(node)
	if err != nil {
		return graph, err
	}

	before := len(config.Expressions)
	filtered := config.Expressions[:0]
	for _, expr := range config.Expressions {
		if expr.Key != key {
			filtered = append(filtered, expr)
		}
	}

	if len(filtered) == before {
		return graph, fmt.Errorf("expression key %q not found in node %q", key, nodeName)
	}

	config.Expressions = filtered
	return graph, writeContentBack(node, config)
}
