package tools

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// AddExpression appends a single key→value expression to an expressionNode
// without replacing existing expressions.
//
// Expected params:
//   - nodeName (string): name of the expressionNode
//   - key (string): output variable name (supports dotted path: "deep.nested.field")
//   - value (string): Zen expression formula (e.g. "gpa * 10", "filter(items, # > 5)")
func AddExpression(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, ok := params["nodeName"].(string)
	if !ok || nodeName == "" {
		return graph, fmt.Errorf("nodeName is required")
	}

	key, ok := params["key"].(string)
	if !ok || key == "" {
		return graph, fmt.Errorf("key is required")
	}

	value, ok := params["value"].(string)
	if !ok {
		return graph, fmt.Errorf("value is required")
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.ExpressionNode)
	if err != nil {
		return graph, err
	}

	config, err := parseExpressionConfig(node)
	if err != nil {
		config = &entities.ExpressionConfig{}
	}

	// Reject duplicates — use update_expression to change an existing key.
	for _, expr := range config.Expressions {
		if expr.Key == key {
			return graph, fmt.Errorf("expression key %q already exists; use update_expression to change it", key)
		}
	}

	config.Expressions = append(config.Expressions, entities.Expression{
		ID:    uuid.New().String(),
		Key:   key,
		Value: value,
	})

	return graph, writeContentBack(node, config)
}
