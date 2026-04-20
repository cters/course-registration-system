package tools

import (
	"context"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// AddSwitchCase adds a conditional case branch to a switch node.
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

	return graph, writeContentBack(node, config)
}
