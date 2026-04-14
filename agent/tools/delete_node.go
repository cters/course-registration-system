package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
)

// DeleteNode removes a node from the graph.
// All edges connected to the node must be deleted first.
func DeleteNode(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	var nodeID string
	for id, node := range graph.Nodes {
		if node.Name == nodeName {
			nodeID = id
			break
		}
	}

	if nodeID == "" {
		return graph, fmt.Errorf("node not found: %s", nodeName)
	}

	for _, edge := range graph.Edges {
		if edge.SourceID == nodeID || edge.TargetID == nodeID {
			return graph, fmt.Errorf("cannot delete node %s: has connected edges", nodeName)
		}
	}

	delete(graph.Nodes, nodeID)
	return graph, nil
}
