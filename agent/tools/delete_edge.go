package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// DeleteEdge removes a directed connection between two nodes.
func DeleteEdge(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	sourceName := params["sourceName"].(string)
	targetName := params["targetName"].(string)

	sourceID := findNodeIDByName(graph, sourceName)
	targetID := findNodeIDByName(graph, targetName)

	if sourceID == "" || targetID == "" {
		return graph, fmt.Errorf("node not found")
	}

	newEdges := make([]entities.Edge, 0, len(graph.Edges))
	found := false
	for _, edge := range graph.Edges {
		if edge.SourceID == sourceID && edge.TargetID == targetID {
			found = true
			continue
		}
		newEdges = append(newEdges, edge)
	}

	if !found {
		return graph, fmt.Errorf("edge not found: %s→%s", sourceName, targetName)
	}

	graph.Edges = newEdges
	return graph, nil
}
