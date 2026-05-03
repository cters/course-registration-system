package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
)

// AddEdge creates a directed connection between two nodes.
func AddEdge(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	sourceName := params["sourceName"].(string)
	targetName := params["targetName"].(string)

	var sourceHandle *string
	if h, ok := params["sourceHandle"].(string); ok && h != "" {
		sourceHandle = &h
	}

	sourceID := findNodeIDByName(graph, sourceName)
	targetID := findNodeIDByName(graph, targetName)

	if sourceID == "" {
		return graph, fmt.Errorf("source node not found: %s", sourceName)
	}
	if targetID == "" {
		return graph, fmt.Errorf("target node not found: %s", targetName)
	}

	if err := graph.AddEdge(sourceID, targetID, sourceHandle); err != nil {
		return graph, fmt.Errorf("failed to add edge %s→%s: %w", sourceName, targetName, err)
	}
	return graph, nil
}
