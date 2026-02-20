package services

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
)

type ActionExecutor struct {
	graphExecutor *GraphExecutionService
}

func NewActionExecutor(graphExecutor *GraphExecutionService) *ActionExecutor {
	return &ActionExecutor{
		graphExecutor: graphExecutor,
	}
}

// structuralActions are actions that modify graph topology and require post-validation.
var structuralActions = map[string]bool{
	"add_node":    true,
	"delete_node": true,
	"add_edge":    true,
	"delete_edge": true,
}

// ExecuteWithValidation executes an action and runs lightweight graph validation
func (e *ActionExecutor) ExecuteWithValidation(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	action *prompts.ActionResponse,
) (*aggregates.DecisionGraph, error) {
	result, err := e.ExecuteAction(ctx, graph, action)
	if err != nil {
		return result, err
	}

	// Only validate after structural changes
	if structuralActions[action.Action] {
		if validErr := validateStructural(result); validErr != nil {
			return graph, &ValidationError{
				Result: &prompts.ValidationResult{
					IsValid: false,
					Errors:  []string{validErr.Error()},
				},
			}
		}
	}

	return result, nil
}

// validateStructural runs lightweight checks (cycles + dangling edges only).
func validateStructural(graph *aggregates.DecisionGraph) error {
	result := graph.ValidateStructural()
	if !result.IsValid() {
		return fmt.Errorf("structural validation failed: %s", result.Error())
	}
	return nil
}

func (e *ActionExecutor) ExecuteAction(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	action *prompts.ActionResponse,
) (*aggregates.DecisionGraph, error) {

	switch action.Action {

	// === Graph Structure Operations ===
	case "add_node":
		return e.handleAddNode(graph, action.Parameters)

	case "delete_node":
		return e.handleDeleteNode(graph, action.Parameters)

	case "add_edge":
		return e.handleAddEdge(graph, action.Parameters)

	case "delete_edge":
		return e.handleDeleteEdge(graph, action.Parameters)

	// === Decision Table Operations ===
	case "configure_decision_table":
		return e.handleConfigureDecisionTable(graph, action.Parameters)

	case "update_decision_table_rule":
		return e.handleUpdateTableRule(graph, action.Parameters)

	case "add_decision_table_rule":
		return e.handleAddTableRule(graph, action.Parameters)

	case "delete_decision_table_rule":
		return e.handleDeleteTableRule(graph, action.Parameters)

	// === Switch Node Operations ===
	case "add_switch_case":
		return e.handleAddSwitchCase(graph, action.Parameters)

	case "update_switch_case":
		return e.handleUpdateSwitchCase(graph, action.Parameters)

	case "remove_switch_case":
		return e.handleRemoveSwitchCase(graph, action.Parameters)

	// === Expression Operations ===
	case "update_expression":
		return e.handleUpdateExpression(graph, action.Parameters)

	// === Meta Operations ===
	case "validate_graph":
		return e.handleValidateGraph(graph)

	case "ask_user":
		return graph, &AskUserError{
			Question: action.Parameters["question"].(string),
			Options:  convertToStringSlice(action.Parameters["options"]),
			Context:  getStringParam(action.Parameters, "context"),
		}

	case "REFUSE":
		return graph, &RefusalError{
			Reason:     action.Parameters["reason"].(string),
			Suggestion: getStringParam(action.Parameters, "suggestion"),
		}

	default:
		return graph, fmt.Errorf("unknown action: %s", action.Action)
	}
}

// === Graph Structure Handlers ===

func (e *ActionExecutor) handleAddNode(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {

	nodeName := params["name"].(string)
	nodeType := params["type"].(string)

	nodeID := generateUUID()

	newNode := &entities.Node{
		ID:   nodeID,
		Name: nodeName,
		Type: entities.NodeType(nodeType),
	}

	// Optional: position
	if pos, ok := params["position"].(map[string]interface{}); ok {
		x := 0
		y := 0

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
		return graph, fmt.Errorf("failed to add node: %w", err)
	}

	return graph, nil
}

func (e *ActionExecutor) handleDeleteNode(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {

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

	hasEdges := false
	for _, edge := range graph.Edges {
		if edge.SourceID == nodeID || edge.TargetID == nodeID {
			hasEdges = true
			break
		}
	}

	if hasEdges {
		return graph, fmt.Errorf("cannot delete node %s: has connected edges", nodeName)
	}

	delete(graph.Nodes, nodeID)
	return graph, nil
}

func (e *ActionExecutor) handleAddEdge(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {

	sourceName := params["sourceName"].(string)
	targetName := params["targetName"].(string)

	sourceID := e.findNodeIDByName(graph, sourceName)
	targetID := e.findNodeIDByName(graph, targetName)

	if sourceID == "" {
		return graph, fmt.Errorf("source node not found: %s", sourceName)
	}
	if targetID == "" {
		return graph, fmt.Errorf("target node not found: %s", targetName)
	}

	if err := graph.AddEdge(sourceID, targetID); err != nil {
		return graph, fmt.Errorf("failed to add edge %s→%s: %w", sourceName, targetName, err)
	}

	return graph, nil
}

func (e *ActionExecutor) handleDeleteEdge(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {

	sourceName := params["sourceName"].(string)
	targetName := params["targetName"].(string)

	sourceID := e.findNodeIDByName(graph, sourceName)
	targetID := e.findNodeIDByName(graph, targetName)

	if sourceID == "" || targetID == "" {
		return graph, fmt.Errorf("node not found")
	}

	newEdges := []entities.Edge{}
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
