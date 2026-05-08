package tools

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
)

// Refuse returns a RefusalError when the AI rejects an invalid or unsafe request.
func Refuse(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	return graph, &RefusalError{
		Reason:     params["reason"].(string),
		Suggestion: getStringParam(params, "suggestion"),
	}
}
