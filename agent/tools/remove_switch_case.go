package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// RemoveSwitchCase removes a case branch from a switch node.
// All edges connected to this case's sourceHandle must be deleted first.
func RemoveSwitchCase(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	caseID := params["caseId"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
	if err != nil {
		return graph, err
	}

	config, err := parseSwitchConfig(node)
	if err != nil {
		return graph, err
	}

	newStmts := make([]entities.SwitchStatement, 0, len(config.Statements))
	found := false
	for _, stmt := range config.Statements {
		if stmt.ID == caseID {
			found = true
			continue
		}
		newStmts = append(newStmts, stmt)
	}
	if !found {
		return graph, fmt.Errorf("case not found: %s", caseID)
	}
	config.Statements = newStmts

	return graph, writeContentBack(node, config)
}
