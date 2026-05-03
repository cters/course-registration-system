package tools

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// UpdateExpression replaces all expressions in an expression node.
func UpdateExpression(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.ExpressionNode)
	if err != nil {
		return graph, err
	}

	config, err := parseExpressionConfig(node)
	if err != nil {
		return graph, err
	}

	exprsRaw, ok := params["expressions"].([]interface{})
	if !ok {
		return graph, fmt.Errorf("invalid expressions parameter")
	}

	newExprs := make([]entities.Expression, 0, len(exprsRaw))
	for _, raw := range exprsRaw {
		exprMap, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		newExprs = append(newExprs, entities.Expression{
			ID:    uuid.New().String(),
			Key:   fmt.Sprintf("%v", exprMap["key"]),
			Value: fmt.Sprintf("%v", exprMap["value"]),
		})
	}
	config.Expressions = newExprs

	return graph, writeContentBack(node, config)
}
