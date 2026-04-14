package tools

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
)

// AskUser returns an AskUserError to signal the AI needs clarification.
func AskUser(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	return graph, &AskUserError{
		Question: params["question"].(string),
		Options:  convertToStringSlice(params["options"]),
		Context:  getStringParam(params, "context"),
	}
}
