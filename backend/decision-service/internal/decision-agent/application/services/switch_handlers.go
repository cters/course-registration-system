package services

import (
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// handleAddSwitchCase adds a case to switch node
func (e *ActionExecutor) handleAddSwitchCase(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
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

// handleUpdateSwitchCase updates a switch case condition
func (e *ActionExecutor) handleUpdateSwitchCase(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	caseID := params["caseId"].(string)
	newCondition := params["condition"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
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

// handleRemoveSwitchCase removes a case from switch node
func (e *ActionExecutor) handleRemoveSwitchCase(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	caseID := params["caseId"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.SwitchNode)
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
