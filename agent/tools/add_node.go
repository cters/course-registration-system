package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// AddNode adds a new node to the decision graph.
func AddNode(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, _ := params["name"].(string)
	nodeType, _ := params["type"].(string)

	if err := sanitizeNodeName(nodeName); err != nil {
		return graph, err
	}

	if len(graph.Nodes) >= MaxGraphNodes {
		return graph, &RefusalError{
			Reason: fmt.Sprintf(
				"graph already has %d nodes; cannot exceed the safety cap of %d",
				len(graph.Nodes), MaxGraphNodes,
			),
			Suggestion: "consolidate logic, split into multiple decisions, or remove unused nodes",
		}
	}

	nodeID := generateUUID()

	newNode := &entities.Node{
		ID:   nodeID,
		Name: nodeName,
		Type: entities.NodeType(nodeType),
	}

	// Optional: visual position
	if pos, ok := params["position"].(map[string]interface{}); ok {
		x, y := 0, 0
		if xVal, ok := pos["x"]; ok {
			switch v := xVal.(type) {
			case float64:
				x = int(v)
			case int:
				x = v
			}
		}
		if yVal, ok := pos["y"]; ok {
			switch v := yVal.(type) {
			case float64:
				y = int(v)
			case int:
				y = v
			}
		}
		newNode.Position = entities.Position{X: x, Y: y}
	}

	if err := graph.AddNode(newNode); err != nil {
		return graph, fmt.Errorf("add_node: %w", err)
	}
	return graph, nil
}
