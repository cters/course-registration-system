package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// UpdateSwitchCase changes the condition expression of an existing switch case.
func UpdateSwitchCase(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	caseID := params["caseId"].(string)
	newCondition := params["condition"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
	if err != nil {
		return graph, err
	}

	config, err := parseSwitchConfig(node)
	if err != nil {
		return graph, err
	}

	found := false
	for i, stmt := range config.Statements {
		if stmt.ID == caseID {
			config.Statements[i].Condition = newCondition
			found = true
			break
		}
	}
	if !found {
		return graph, fmt.Errorf("case not found: %s", caseID)
	}

	return graph, writeContentBack(node, config)
}
