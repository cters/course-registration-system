package services

import (
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
)

// handleUpdateExpression updates expression node
func (e *ActionExecutor) handleUpdateExpression(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.ExpressionNode)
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

// handleValidateGraph delegates to the domain GraphValidator (Phase 1).
func (e *ActionExecutor) handleValidateGraph(
	graph *aggregates.DecisionGraph,
) (*aggregates.DecisionGraph, error) {
	domainResult := graph.Validate()

	if !domainResult.IsValid() {
		// Convert domain errors to prompts.ValidationResult for AI feedback
		errMsgs := make([]string, 0, len(domainResult.Errors))
		for _, e := range domainResult.Errors {
			errMsgs = append(errMsgs, e.Message)
		}
		result := &prompts.ValidationResult{
			IsValid: false,
			Errors:  errMsgs,
		}
		return graph, &ValidationError{Result: result}
	}

	return graph, nil
}
