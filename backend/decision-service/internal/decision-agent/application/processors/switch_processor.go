package processors

import (
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/evaluators"
)

// SwitchProcessor handles switch node logic (conditional branching)
type SwitchProcessor struct{}

func NewSwitchProcessor() *SwitchProcessor {
	return &SwitchProcessor{}
}

func (p *SwitchProcessor) Process(ctx map[string]interface{}, node *entities.Node) (string, error) {
	var config entities.SwitchConfig
	
	// Convert map to JSON bytes first
	contentBytes, err := json.Marshal(node.Content)
	if err != nil {
		return "", fmt.Errorf("failed to marshal content for node %s: %w", node.ID, err)
	}
	
	if err := json.Unmarshal(contentBytes, &config); err != nil {
		return "", fmt.Errorf(
			"failed to parse switch config for node %s: %w",
			node.ID, err,
		)
	}

	var defaultStatement *entities.SwitchStatement

	// Iterate through statements to find first match
	for _, statement := range config.Statements {
		if statement.IsDefault {
			d := statement
			defaultStatement = &d
			continue
		}

		isMatch, err := evaluators.EvaluateCondition(ctx, statement.Condition)
		if err != nil {
			return "", fmt.Errorf(
				"condition evaluation failed in node %s: %w",
				node.ID, err,
			)
		}

		if isMatch {
			return statement.ID, nil
		}
	}

	// Use default if no match found
	if defaultStatement != nil {
		return defaultStatement.ID, nil
	}

	return "", fmt.Errorf(
		"no matching condition found in switch node %s and no default provided",
		node.ID,
	)
}
