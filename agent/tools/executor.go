package tools

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/prompts"
)

// toolFn is the signature all tool functions must implement.
type toolFn func(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error)

// registry maps action names to their implementation.
var registry = map[string]toolFn{
	// Graph structure
	"add_node":    AddNode,
	"delete_node": DeleteNode,
	"add_edge":    AddEdge,
	"delete_edge": DeleteEdge,

	// Decision table
	"configure_decision_table":   ConfigureDecisionTable,
	"add_decision_table_rule":    AddDecisionTableRule,
	"update_decision_table_rule": UpdateDecisionTableRule,
	"delete_decision_table_rule": DeleteDecisionTableRule,

	// Switch node
	"add_switch_case":    AddSwitchCase,
	"update_switch_case": UpdateSwitchCase,
	"remove_switch_case": RemoveSwitchCase,

	// Expression node
	"update_expression": UpdateExpression,
	"add_expression":    AddExpression,
	"delete_expression": DeleteExpression,

	// Function node (Zen Engine JS handler)
	"update_function_node": UpdateFunctionNode,

	// Custom node (Zen Engine registered Go handler)
	"configure_custom_node": ConfigureCustomNode,

	// Meta
	"validate_graph": ValidateGraph,
	"ask_user":       AskUser,
	"REFUSE":         Refuse,
}

// structuralActions are actions that modify graph topology and require post-validation.
var structuralActions = map[string]bool{
	"add_node":    true,
	"delete_node": true,
	"add_edge":    true,
	"delete_edge": true,
}

// ExecuteAction dispatches an ActionResponse to the appropriate tool function.
func ExecuteAction(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	action *prompts.ActionResponse,
) (*aggregates.DecisionGraph, error) {
	fn, ok := registry[action.Action]
	if !ok {
		return graph, fmt.Errorf("unknown action: %s", action.Action)
	}
	return fn(ctx, graph, action.Parameters)
}

// ExecuteWithValidation executes an action and runs lightweight graph validation
// after any structural change (add/delete node or edge).
func ExecuteWithValidation(
	ctx context.Context,
	graph *aggregates.DecisionGraph,
	action *prompts.ActionResponse,
) (*aggregates.DecisionGraph, error) {
	result, err := ExecuteAction(ctx, graph, action)
	if err != nil {
		return result, err
	}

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

func validateStructural(graph *aggregates.DecisionGraph) error {
	result := graph.ValidateStructural()
	if !result.IsValid() {
		return fmt.Errorf("structural validation failed: %s", result.Error())
	}
	return nil
}
