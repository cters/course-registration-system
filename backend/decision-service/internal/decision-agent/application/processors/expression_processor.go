package processors

import (
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/evaluators"
)

// ExpressionProcessor handles expression node logic (context mutation)
type ExpressionProcessor struct{}

func NewExpressionProcessor() *ExpressionProcessor {
	return &ExpressionProcessor{}
}

func (p *ExpressionProcessor) Process(ctx map[string]interface{}, node *entities.Node) (string, error) {
	var config entities.ExpressionConfig
	
	// Convert map to JSON bytes first
	contentBytes, err := json.Marshal(node.Content)
	if err != nil {
		return "", fmt.Errorf("failed to marshal content for node %s: %w", node.ID, err)
	}
	
	if err := json.Unmarshal(contentBytes, &config); err != nil {
		return "", fmt.Errorf(
			"failed to parse expression config for node %s: %w",
			node.ID, err,
		)
	}

	// Execute all expressions and mutate context
	for _, expr := range config.Expressions {
		result, err := evaluators.EvaluateExpression(expr.Value, ctx)
		if err != nil {
			return "", fmt.Errorf(
				"expression failed in node %s: %w",
				node.ID, err,
			)
		}

		ctx[expr.Key] = result
	}

	return "", nil
}
