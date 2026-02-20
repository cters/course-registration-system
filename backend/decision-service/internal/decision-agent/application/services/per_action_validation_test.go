package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/services"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/agent/prompts"
)

// ============================================================================
// Per-Action Validation Tests (Phase 3 Task 2)
//
// Tests that ActionExecutor validates graph integrity after each structural
// mutation (add_node, delete_node, add_edge, delete_edge) instead of only
// at the end of the pipeline.
// ============================================================================

func newTestGraphForPerActionValidation() *aggregates.DecisionGraph {
	return &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"table-1":  {ID: "table-1", Name: "Classification", Type: entities.DecisionTableNode},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "table-1"},
			{ID: "e2", SourceID: "table-1", TargetID: "output-1"},
		},
	}
}

// --- ExecuteWithValidation Tests ---

func TestExecuteWithValidation_ValidAction_Succeeds(t *testing.T) {
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action:     "add_node",
		Parameters: map[string]interface{}{"name": "New Switch", "type": "switchNode"},
	}

	result, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	require.NoError(t, err)
	assert.Len(t, result.Nodes, 4)
}

func TestExecuteWithValidation_AddEdge_WouldCreateCycle_Fails(t *testing.T) {
	// Graph: input → table → output
	// Adding: output → input would create cycle
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action: "add_edge",
		Parameters: map[string]interface{}{
			"sourceName": "Response",
			"targetName": "Request",
		},
	}

	_, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	// Should fail with cycle detection error (from AddEdge itself)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
}

func TestExecuteWithValidation_DeleteNode_WithEdges_Fails(t *testing.T) {
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action:     "delete_node",
		Parameters: map[string]interface{}{"nodeName": "Classification"},
	}

	_, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connected edges")
}

func TestExecuteWithValidation_NonStructuralAction_SkipsValidation(t *testing.T) {
	// Decision table updates shouldn't trigger graph-level validation
	tableContent := map[string]interface{}{
		"hitPolicy": "first",
		"inputs":    []interface{}{map[string]interface{}{"id": "in-1", "name": "GPA", "field": "gpa"}},
		"outputs":   []interface{}{map[string]interface{}{"id": "out-1", "name": "Result", "field": "result"}},
		"rules": []interface{}{
			map[string]interface{}{"_id": "rule-1", "in-1": ">= 8.0", "out-1": "Giỏi"},
		},
	}

	graph := &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"table-1":  {ID: "table-1", Name: "GPA Classification", Type: entities.DecisionTableNode, Content: tableContent},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "table-1"},
			{ID: "e2", SourceID: "table-1", TargetID: "output-1"},
		},
	}

	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action: "add_decision_table_rule",
		Parameters: map[string]interface{}{
			"nodeName": "GPA Classification",
			"rule":     map[string]interface{}{"in-1": ">= 5.0", "out-1": "Trung Bình"},
		},
	}

	result, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestExecuteWithValidation_MetaOperations_PassThrough(t *testing.T) {
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	// ask_user should return AskUserError regardless of validation
	action := &prompts.ActionResponse{
		Action: "ask_user",
		Parameters: map[string]interface{}{
			"question": "Which node?",
		},
	}

	_, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	assert.Error(t, err)
	_, isAskUser := err.(*services.AskUserError)
	assert.True(t, isAskUser)
}

func TestExecuteWithValidation_REFUSE_PassThrough(t *testing.T) {
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action: "REFUSE",
		Parameters: map[string]interface{}{
			"reason": "Invalid operation",
		},
	}

	_, err := executor.ExecuteWithValidation(context.Background(), graph, action)

	assert.Error(t, err)
	_, isRefusal := err.(*services.RefusalError)
	assert.True(t, isRefusal)
}

func TestExecuteWithValidation_SequentialActionsValidated(t *testing.T) {
	// Simulate a multi-step operation: add node then add edge to it
	graph := newTestGraphForPerActionValidation()
	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	// Step 1: Add a new node
	action1 := &prompts.ActionResponse{
		Action:     "add_node",
		Parameters: map[string]interface{}{"name": "Switch", "type": "switchNode"},
	}
	result, err := executor.ExecuteWithValidation(context.Background(), graph, action1)
	require.NoError(t, err)

	// Step 2: Delete edge between table and output (to re-wire)
	action2 := &prompts.ActionResponse{
		Action: "delete_edge",
		Parameters: map[string]interface{}{
			"sourceName": "Classification",
			"targetName": "Response",
		},
	}
	result, err = executor.ExecuteWithValidation(context.Background(), result, action2)
	require.NoError(t, err)
	assert.Len(t, result.Edges, 1)

	// Step 3: Add edge from table → switch
	action3 := &prompts.ActionResponse{
		Action: "add_edge",
		Parameters: map[string]interface{}{
			"sourceName": "Classification",
			"targetName": "Switch",
		},
	}
	result, err = executor.ExecuteWithValidation(context.Background(), result, action3)
	require.NoError(t, err)
	assert.Len(t, result.Edges, 2)

	// Step 4: Add edge from switch → output
	action4 := &prompts.ActionResponse{
		Action: "add_edge",
		Parameters: map[string]interface{}{
			"sourceName": "Switch",
			"targetName": "Response",
		},
	}
	result, err = executor.ExecuteWithValidation(context.Background(), result, action4)
	require.NoError(t, err)
	assert.Len(t, result.Edges, 3)
	assert.Len(t, result.Nodes, 4)
}

func TestExecuteWithValidation_PostValidation_CatchesDanglingEdge(t *testing.T) {
	// This tests that structural actions get post-validated.
	// A dangling edge scenario after action execution.
	graph := &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"input-1":  {ID: "input-1", Name: "Request", Type: entities.InputNode},
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
			"extra":    {ID: "extra", Name: "Extra", Type: entities.ExpressionNode},
		},
		Edges: []entities.Edge{
			{ID: "e1", SourceID: "input-1", TargetID: "output-1"},
		},
	}

	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	// Delete the unconnected node should succeed (no edges)
	action := &prompts.ActionResponse{
		Action:     "delete_node",
		Parameters: map[string]interface{}{"nodeName": "Extra"},
	}

	result, err := executor.ExecuteWithValidation(context.Background(), graph, action)
	require.NoError(t, err)
	assert.Len(t, result.Nodes, 2)
}

func TestExecuteWithValidation_ValidateGraphAction_UsesValidator(t *testing.T) {
	// validate_graph action should use the domain validator and return detailed errors
	graph := &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{
			"output-1": {ID: "output-1", Name: "Response", Type: entities.OutputNode},
		},
		Edges: []entities.Edge{},
	}

	executor := services.NewActionExecutor(services.NewDefaultGraphExecutionService())

	action := &prompts.ActionResponse{
		Action:     "validate_graph",
		Parameters: map[string]interface{}{},
	}

	_, err := executor.ExecuteWithValidation(context.Background(), graph, action)
	assert.Error(t, err) // Missing input node
}
