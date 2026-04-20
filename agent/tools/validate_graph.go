package tools

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
)

// ValidateGraph runs comprehensive graph validation and returns a ValidationError if invalid.
func ValidateGraph(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	domainResult := graph.Validate()

	if !domainResult.IsValid() {
		errMsgs := make([]string, 0, len(domainResult.Errors))
		for _, e := range domainResult.Errors {
			errMsgs = append(errMsgs, e.Message)
		}
		return graph, &ValidationError{
			Result: &prompts.ValidationResult{
				IsValid: false,
				Errors:  errMsgs,
			},
		}
	}

	return graph, nil
}
