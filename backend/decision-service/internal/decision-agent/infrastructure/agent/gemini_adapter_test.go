package infrastructure

import (
	"testing"

	"github.com/google/generative-ai-go/genai"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// ParseFunctionCall Tests — validates ALL 14 tool signatures
// ============================================================================

func TestParseFunctionCall_AddNode_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: map[string]interface{}{"name": "TestNode", "type": "switchNode"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddNode_MissingName(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: map[string]interface{}{"type": "switchNode"},
	}
	assert.Error(t, ParseFunctionCall(action))
	assert.Contains(t, ParseFunctionCall(action).Error(), "name")
}

func TestParseFunctionCall_AddNode_MissingType(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: map[string]interface{}{"name": "TestNode"},
	}
	assert.Error(t, ParseFunctionCall(action))
	assert.Contains(t, ParseFunctionCall(action).Error(), "type")
}

func TestParseFunctionCall_AddNode_InvalidType(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: map[string]interface{}{"name": "TestNode", "type": "invalidType"},
	}
	err := ParseFunctionCall(action)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid node type")
}

func TestParseFunctionCall_DeleteNode_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_node",
		Args: map[string]interface{}{"nodeName": "MyNode"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_DeleteNode_MissingNodeName(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_node",
		Args: map[string]interface{}{},
	}
	assert.Error(t, ParseFunctionCall(action))
	assert.Contains(t, ParseFunctionCall(action).Error(), "nodeName")
}

func TestParseFunctionCall_AddEdge_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_edge",
		Args: map[string]interface{}{"sourceName": "A", "targetName": "B"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddEdge_MissingSource(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_edge",
		Args: map[string]interface{}{"targetName": "B"},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddEdge_MissingTarget(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_edge",
		Args: map[string]interface{}{"sourceName": "A"},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_DeleteEdge_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_edge",
		Args: map[string]interface{}{"sourceName": "A", "targetName": "B"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_DeleteEdge_MissingParams(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_edge",
		Args: map[string]interface{}{"sourceName": "A"},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateDecisionTableRule_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
			"ruleId":   "rule-1",
			"updates":  map[string]interface{}{"col1": "val1"},
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateDecisionTableRule_MissingNodeName(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_decision_table_rule",
		Args: map[string]interface{}{
			"ruleId":  "rule-1",
			"updates": map[string]interface{}{"col1": "val1"},
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateDecisionTableRule_MissingRuleId(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
			"updates":  map[string]interface{}{"col1": "val1"},
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddDecisionTableRule_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
			"rule":     map[string]interface{}{"col1": "val1"},
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddDecisionTableRule_MissingRule(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_DeleteDecisionTableRule_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
			"ruleId":   "rule-1",
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_DeleteDecisionTableRule_MissingRuleId(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "delete_decision_table_rule",
		Args: map[string]interface{}{
			"nodeName": "Table1",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddSwitchCase_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_switch_case",
		Args: map[string]interface{}{
			"nodeName":  "Switch1",
			"condition": "x > 5",
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AddSwitchCase_MissingNodeName(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_switch_case",
		Args: map[string]interface{}{
			"condition": "x > 5",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateSwitchCase_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_switch_case",
		Args: map[string]interface{}{
			"nodeName":  "Switch1",
			"caseId":    "case-1",
			"condition": "x > 10",
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateSwitchCase_MissingCaseId(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_switch_case",
		Args: map[string]interface{}{
			"nodeName":  "Switch1",
			"condition": "x > 10",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_RemoveSwitchCase_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "remove_switch_case",
		Args: map[string]interface{}{
			"nodeName": "Switch1",
			"caseId":   "case-1",
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_RemoveSwitchCase_MissingCaseId(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "remove_switch_case",
		Args: map[string]interface{}{
			"nodeName": "Switch1",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateExpression_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_expression",
		Args: map[string]interface{}{
			"nodeName": "Expr1",
			"expressions": []interface{}{
				map[string]interface{}{"key": "total", "value": "a + b"},
			},
		},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateExpression_MissingNodeName(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_expression",
		Args: map[string]interface{}{
			"expressions": []interface{}{
				map[string]interface{}{"key": "total", "value": "a + b"},
			},
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UpdateExpression_MissingExpressions(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "update_expression",
		Args: map[string]interface{}{
			"nodeName": "Expr1",
		},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AskUser_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "ask_user",
		Args: map[string]interface{}{"question": "Which node?"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_AskUser_MissingQuestion(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "ask_user",
		Args: map[string]interface{}{},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_ValidateGraph_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "validate_graph",
		Args: map[string]interface{}{},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_REFUSE_Valid(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "REFUSE",
		Args: map[string]interface{}{"reason": "Invalid request"},
	}
	assert.NoError(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_REFUSE_MissingReason(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "REFUSE",
		Args: map[string]interface{}{},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_UnknownAction_ReturnsError(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "totally_fake_action",
		Args: map[string]interface{}{},
	}
	err := ParseFunctionCall(action)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown")
}

func TestParseFunctionCall_EmptyArgs(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: map[string]interface{}{},
	}
	assert.Error(t, ParseFunctionCall(action))
}

func TestParseFunctionCall_NilArgs(t *testing.T) {
	action := &genai.FunctionCall{
		Name: "add_node",
		Args: nil,
	}
	assert.Error(t, ParseFunctionCall(action))
}

// ============================================================================
// ValidateAllActions Tests — batch validation
// ============================================================================

func TestValidateAllActions_AllValid(t *testing.T) {
	actions := []*genai.FunctionCall{
		{Name: "add_node", Args: map[string]interface{}{"name": "N1", "type": "switchNode"}},
		{Name: "add_edge", Args: map[string]interface{}{"sourceName": "A", "targetName": "N1"}},
	}
	errs := ValidateAllActions(actions)
	assert.Empty(t, errs)
}

func TestValidateAllActions_SomeInvalid(t *testing.T) {
	actions := []*genai.FunctionCall{
		{Name: "add_node", Args: map[string]interface{}{"name": "N1", "type": "switchNode"}},
		{Name: "add_edge", Args: map[string]interface{}{"sourceName": "A"}}, // missing targetName
		{Name: "delete_node", Args: map[string]interface{}{}},               // missing nodeName
	}
	errs := ValidateAllActions(actions)
	assert.Len(t, errs, 2)
}

func TestValidateAllActions_Empty(t *testing.T) {
	errs := ValidateAllActions([]*genai.FunctionCall{})
	assert.Empty(t, errs)
}

func TestValidateAllActions_Nil(t *testing.T) {
	errs := ValidateAllActions(nil)
	assert.Empty(t, errs)
}
