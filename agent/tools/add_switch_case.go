package tools

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// AddSwitchCase adds a conditional case branch to a switch node.
// If the optional "targetNodeName" parameter is provided the outgoing edge for the new
// case is also created atomically, avoiding a dangling branch.
func AddSwitchCase(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
	if err != nil {
		return graph, err
	}

	config, err := parseSwitchConfig(node)
	if err != nil {
		return graph, err
	}

	newStmt := entities.SwitchStatement{
		ID:        uuid.New().String(),
		Condition: getStringParam(params, "condition"),
		IsDefault: getBoolParam(params, "isDefault"),
	}
	config.Statements = append(config.Statements, newStmt)

	if err := writeContentBack(node, config); err != nil {
		return graph, err
	}

	// Atomically create the outgoing edge when a target is specified.
	if targetName := getStringParam(params, "targetNodeName"); targetName != "" {
		targetID := findNodeIDByName(graph, targetName)
		if targetID == "" {
			return graph, fmt.Errorf("target node not found: %s", targetName)
		}
		handle := newStmt.ID
		if err := graph.AddEdge(node.ID, targetID, &handle); err != nil {
			return graph, fmt.Errorf("failed to add edge %s→%s: %w", nodeName, targetName, err)
		}
	}

	return graph, nil
}
