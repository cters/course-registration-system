package services_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/services"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
)

// --- Helpers ---

func newTestGraph() *aggregates.DecisionGraph {
	return &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "output-1"},
		},
	}
}

func newTestGraphWithDecisionTable() *aggregates.DecisionGraph {
	tableContent := map[string]interface{}{
		"hitPolicy": "first",
		"inputs": []interface{}{
			map[string]interface{}{"id": "in-1", "name": "GPA", "field": "gpa"},
		},
		"outputs": []interface{}{
			map[string]interface{}{"id": "out-1", "name": "Result", "field": "result"},
		},
		"rules": []interface{}{
			map[string]interface{}{"_id": "rule-1", "in-1": ">= 8.0", "out-1": "Giỏi"},
			map[string]interface{}{"_id": "rule-2", "in-1": ">= 6.5", "out-1": "Khá"},
		},
	}

	return &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1": {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"table-1": {ID: "table-1", Name: "GPA Classification", Type: entities.DecisionTableNode, Content: tableContent},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "table-1"},
			{ID: "e2", SourceID: "table-1", TargetID: "output-1"},
		},
	}
}

func newTestGraphWithSwitch() *aggregates.DecisionGraph {
	switchContent := map[string]interface{}{
		"hitPolicy": "first",
		"statements": []interface{}{
			map[string]interface{}{"id": "stmt-1", "condition": "credits >= 120", "isDefault": false},
			map[string]interface{}{"id": "stmt-2", "condition": "", "isDefault": true},
		},
	}

	return &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"switch-1": {ID: "switch-1", Name: "Credit Check", Type: entities.SwitchNode, Content: switchContent},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "switch-1"},
		},
	}
}

func newTestGraphWithExpression() *aggregates.DecisionGraph {
	exprContent := map[string]interface{}{
		"expressions": []interface{}{
			map[string]interface{}{"id": "expr-1", "key": "total", "value": "math + physics"},
		},
		"passThrough":   true,
		"executionMode":  "sequential",
	}

	return &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1": {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"expr-1":  {ID: "expr-1", Name: "Calculator", Type: entities.ExpressionNode, Content: exprContent},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "expr-1"},
			{ID: "e2", SourceID: "expr-1", TargetID: "output-1"},
		},
	}
}

func executeAction(t *testing.T, graph *aggregates.DecisionGraph, actionName string, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	t.Helper()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())
	action := &prompts.ActionResponse{
		Action:     actionName,
		Parameters: params,
	}
	return executor.ExecuteAction(context.Background(), graph, action)
}

// ============================================================================
// Decision Table Tests
// ============================================================================

func TestHandleAddTableRule(t *testing.T) {
	t.Run("add rule to decision table", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		result, err := executeAction(t, graph, "add_decision_table_rule", map[string]interface{}{
			"nodeName": "GPA Classification",
			"rule": map[string]interface{}{
				"in-1":  ">= 5.0",
				"out-1": "Trung Bình",
			},
		})

		require.NoError(t, err)
		// Verify rule was added
		tableNode := result.Nodes["table-1"]
		rules := extractRules(t, tableNode)
		assert.Len(t, rules, 3)
	})

	t.Run("error when node not found", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		_, err := executeAction(t, graph, "add_decision_table_rule", map[string]interface{}{
			"nodeName": "NonExistent",
			"rule":     map[string]interface{}{"in-1": ">= 5.0"},
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("error when node is not a decision table", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		_, err := executeAction(t, graph, "add_decision_table_rule", map[string]interface{}{
			"nodeName": "Request",
			"rule":     map[string]interface{}{"in-1": ">= 5.0"},
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a decision table")
	})
}

func TestHandleUpdateTableRule(t *testing.T) {
	t.Run("update existing rule", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		result, err := executeAction(t, graph, "update_decision_table_rule", map[string]interface{}{
			"nodeName": "GPA Classification",
			"ruleId":   "rule-1",
			"updates": map[string]interface{}{
				"out-1": "Xuất Sắc",
			},
		})

		require.NoError(t, err)
		tableNode := result.Nodes["table-1"]
		rules := extractRules(t, tableNode)
		assert.Equal(t, "Xuất Sắc", rules[0]["out-1"])
	})

	t.Run("error when rule not found", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		_, err := executeAction(t, graph, "update_decision_table_rule", map[string]interface{}{
			"nodeName": "GPA Classification",
			"ruleId":   "nonexistent-rule",
			"updates":  map[string]interface{}{"out-1": "Giỏi"},
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rule not found")
	})
}

func TestHandleDeleteTableRule(t *testing.T) {
	t.Run("delete existing rule", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		result, err := executeAction(t, graph, "delete_decision_table_rule", map[string]interface{}{
			"nodeName": "GPA Classification",
			"ruleId":   "rule-1",
		})

		require.NoError(t, err)
		tableNode := result.Nodes["table-1"]
		rules := extractRules(t, tableNode)
		assert.Len(t, rules, 1)
		assert.Equal(t, "rule-2", rules[0]["_id"])
	})

	t.Run("error when rule not found", func(t *testing.T) {
		graph := newTestGraphWithDecisionTable()

		_, err := executeAction(t, graph, "delete_decision_table_rule", map[string]interface{}{
			"nodeName": "GPA Classification",
			"ruleId":   "nonexistent-rule",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rule not found")
	})
}

// ============================================================================
// Switch Node Tests
// ============================================================================

func TestHandleAddSwitchCase(t *testing.T) {
	t.Run("add case to switch node", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		result, err := executeAction(t, graph, "add_switch_case", map[string]interface{}{
			"nodeName":  "Credit Check",
			"condition": "credits >= 60",
		})

		require.NoError(t, err)
		switchNode := result.Nodes["switch-1"]
		statements := extractStatements(t, switchNode)
		assert.Len(t, statements, 3)
	})

	t.Run("add default case", func(t *testing.T) {
		// Graph with no default case
		switchContent := map[string]interface{}{
			"hitPolicy": "first",
			"statements": []interface{}{
				map[string]interface{}{"id": "stmt-1", "condition": "credits >= 120", "isDefault": false},
			},
		}
		graph := &aggregates.DecisionGraph{
			Nodes: map[string]*entities.Node{
				"switch-1": {ID: "switch-1", Name: "Check", Type: entities.SwitchNode, Content: switchContent},
			},
			Edges: []entities.Edge{},
		}

		result, err := executeAction(t, graph, "add_switch_case", map[string]interface{}{
			"nodeName":  "Check",
			"isDefault": true,
		})

		require.NoError(t, err)
		switchNode := result.Nodes["switch-1"]
		statements := extractStatements(t, switchNode)
		assert.Len(t, statements, 2)
		assert.True(t, statements[1].IsDefault)
	})

	t.Run("error when node is not a switch", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		_, err := executeAction(t, graph, "add_switch_case", map[string]interface{}{
			"nodeName":  "Request",
			"condition": "x > 1",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a switch")
	})
}

func TestHandleUpdateSwitchCase(t *testing.T) {
	t.Run("update switch case condition", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		result, err := executeAction(t, graph, "update_switch_case", map[string]interface{}{
			"nodeName":  "Credit Check",
			"caseId":    "stmt-1",
			"condition": "credits >= 150",
		})

		require.NoError(t, err)
		switchNode := result.Nodes["switch-1"]
		statements := extractStatements(t, switchNode)
		assert.Equal(t, "credits >= 150", statements[0].Condition)
	})

	t.Run("error when case not found", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		_, err := executeAction(t, graph, "update_switch_case", map[string]interface{}{
			"nodeName":  "Credit Check",
			"caseId":    "nonexistent",
			"condition": "x > 1",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "case not found")
	})
}

func TestHandleRemoveSwitchCase(t *testing.T) {
	t.Run("remove switch case", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		result, err := executeAction(t, graph, "remove_switch_case", map[string]interface{}{
			"nodeName": "Credit Check",
			"caseId":   "stmt-1",
		})

		require.NoError(t, err)
		switchNode := result.Nodes["switch-1"]
		statements := extractStatements(t, switchNode)
		assert.Len(t, statements, 1)
		assert.Equal(t, "stmt-2", statements[0].ID)
	})

	t.Run("error when case not found", func(t *testing.T) {
		graph := newTestGraphWithSwitch()

		_, err := executeAction(t, graph, "remove_switch_case", map[string]interface{}{
			"nodeName": "Credit Check",
			"caseId":   "nonexistent",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "case not found")
	})
}

// ============================================================================
// Expression Node Tests
// ============================================================================

func TestHandleUpdateExpression(t *testing.T) {
	t.Run("update expressions in node", func(t *testing.T) {
		graph := newTestGraphWithExpression()

		result, err := executeAction(t, graph, "update_expression", map[string]interface{}{
			"nodeName": "Calculator",
			"expressions": []interface{}{
				map[string]interface{}{"key": "average", "value": "total / 2"},
				map[string]interface{}{"key": "passed", "value": "average >= 5"},
			},
		})

		require.NoError(t, err)
		exprNode := result.Nodes["expr-1"]
		exprs := extractExpressions(t, exprNode)
		assert.Len(t, exprs, 2)
		assert.Equal(t, "average", exprs[0].Key)
		assert.Equal(t, "total / 2", exprs[0].Value)
	})

	t.Run("error when node is not an expression", func(t *testing.T) {
		graph := newTestGraphWithExpression()

		_, err := executeAction(t, graph, "update_expression", map[string]interface{}{
			"nodeName": "Request",
			"expressions": []interface{}{
				map[string]interface{}{"key": "x", "value": "1 + 2"},
			},
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a expression node")
	})

	t.Run("error when node not found", func(t *testing.T) {
		graph := newTestGraphWithExpression()

		_, err := executeAction(t, graph, "update_expression", map[string]interface{}{
			"nodeName": "NonExistent",
			"expressions": []interface{}{
				map[string]interface{}{"key": "x", "value": "1"},
			},
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

// ============================================================================
// Validate Graph Tests (using Phase 1 GraphValidator)
// ============================================================================

func TestHandleValidateGraph(t *testing.T) {
	t.Run("valid graph passes", func(t *testing.T) {
		graph := newTestGraph()

		result, err := executeAction(t, graph, "validate_graph", map[string]interface{}{})

		require.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("graph without input node fails", func(t *testing.T) {
		graph := &aggregates.DecisionGraph{
			Nodes: map[string]*entities.Node{
				"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
			},
			Edges: []entities.Edge{},
		}

		_, err := executeAction(t, graph, "validate_graph", map[string]interface{}{})

		assert.Error(t, err)
	})
}

// ============================================================================
// Graph Structure Tests (existing handlers - regression)
// ============================================================================

func TestHandleAddNode(t *testing.T) {
	t.Run("add new node", func(t *testing.T) {
		graph := newTestGraph()

		result, err := executeAction(t, graph, "add_node", map[string]interface{}{
			"name": "GPA Check",
			"type": "decisionTableNode",
		})

		require.NoError(t, err)
		assert.Len(t, result.Nodes, 3)
	})

	t.Run("add node with position", func(t *testing.T) {
		graph := newTestGraph()

		result, err := executeAction(t, graph, "add_node", map[string]interface{}{
			"name": "New Node",
			"type": "switchNode",
			"position": map[string]interface{}{
				"x": float64(100),
				"y": float64(200),
			},
		})

		require.NoError(t, err)
		// Find the new node
		for _, node := range result.Nodes {
			if node.Name == "New Node" {
				assert.Equal(t, 100, node.Position.X)
				assert.Equal(t, 200, node.Position.Y)
				return
			}
		}
		t.Fatal("new node not found")
	})
}

func TestHandleDeleteNode(t *testing.T) {
	t.Run("delete unconnected node", func(t *testing.T) {
		graph := newTestGraph()
		graph.Nodes["extra"] = &entities.Node{ID: "extra", Name: "Extra", Type: entities.ExpressionNode}

		result, err := executeAction(t, graph, "delete_node", map[string]interface{}{
			"nodeName": "Extra",
		})

		require.NoError(t, err)
		assert.Len(t, result.Nodes, 2)
	})

	t.Run("error when node has edges", func(t *testing.T) {
		graph := newTestGraph()

		_, err := executeAction(t, graph, "delete_node", map[string]interface{}{
			"nodeName": "Request",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "connected edges")
	})
}

func TestHandleAddEdge(t *testing.T) {
	t.Run("add edge between nodes", func(t *testing.T) {
		graph := &aggregates.DecisionGraph{
			Nodes: map[string]*entities.Node{
				"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
				"table-1":  {ID: "table-1", Name: "Table", Type: entities.DecisionTableNode},
				"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
			},
			Edges: []entities.Edge{
				{ID: "e1", SourceID: "input-1", TargetID: "table-1"},
			},
		}

		result, err := executeAction(t, graph, "add_edge", map[string]interface{}{
			"sourceName": "Table",
			"targetName": "Response",
		})

		require.NoError(t, err)
		assert.Len(t, result.Edges, 2)
	})
}

func TestHandleDeleteEdge(t *testing.T) {
	t.Run("delete existing edge", func(t *testing.T) {
		graph := newTestGraph()

		result, err := executeAction(t, graph, "delete_edge", map[string]interface{}{
			"sourceName": "Request",
			"targetName": "Response",
		})

		require.NoError(t, err)
		assert.Len(t, result.Edges, 0)
	})
}

// ============================================================================
// Meta Operations Tests
// ============================================================================

func TestHandleAskUser(t *testing.T) {
	graph := newTestGraph()

	_, err := executeAction(t, graph, "ask_user", map[string]interface{}{
		"question": "Which type of node?",
		"options":  []interface{}{"switch", "table"},
		"context":  "User request was ambiguous",
	})

	require.Error(t, err)
	askErr, ok := err.(*services.AskUserError)
	require.True(t, ok)
	assert.Equal(t, "Which type of node?", askErr.Question)
	assert.Len(t, askErr.Options, 2)
}

func TestHandleRefuse(t *testing.T) {
	graph := newTestGraph()

	_, err := executeAction(t, graph, "REFUSE", map[string]interface{}{
		"reason":     "Cannot delete input node",
		"suggestion": "Try modifying the node instead",
	})

	require.Error(t, err)
	refuseErr, ok := err.(*services.RefusalError)
	require.True(t, ok)
	assert.Equal(t, "Cannot delete input node", refuseErr.Reason)
}

func TestHandleUnknownAction(t *testing.T) {
	graph := newTestGraph()

	_, err := executeAction(t, graph, "nonexistent_action", map[string]interface{}{})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown action")
}

// ============================================================================
// Content Extraction Helpers
// ============================================================================

func extractRules(t *testing.T, node *entities.Node) []map[string]string {
	t.Helper()
	contentBytes, err := json.Marshal(node.Content)
	require.NoError(t, err)

	var config entities.TableConfig
	err = json.Unmarshal(contentBytes, &config)
	require.NoError(t, err)

	return config.Rules
}

func extractStatements(t *testing.T, node *entities.Node) []entities.SwitchStatement {
	t.Helper()
	contentBytes, err := json.Marshal(node.Content)
	require.NoError(t, err)

	var config entities.SwitchConfig
	err = json.Unmarshal(contentBytes, &config)
	require.NoError(t, err)

	return config.Statements
}

func extractExpressions(t *testing.T, node *entities.Node) []entities.Expression {
	t.Helper()
	contentBytes, err := json.Marshal(node.Content)
	require.NoError(t, err)

	var config entities.ExpressionConfig
	err = json.Unmarshal(contentBytes, &config)
	require.NoError(t, err)

	return config.Expressions
}
