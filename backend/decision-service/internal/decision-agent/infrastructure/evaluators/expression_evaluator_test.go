package evaluators_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/evaluators"
)

// ============================================================================
// Expression Evaluator Tests - Addition
// ============================================================================

func TestEvaluateExpression_Addition_Simple(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + 10", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 25.0, result)
}

func TestEvaluateExpression_Addition_Zero(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + 0", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 15.0, result)
}

func TestEvaluateExpression_Addition_Negative(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + -5", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 10.0, result)
}

// ============================================================================
// Expression Evaluator Tests - Subtraction
// ============================================================================

func TestEvaluateExpression_Subtraction_Simple(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits - 5", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 10.0, result)
}

func TestEvaluateExpression_Subtraction_Zero(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits - 0", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 15.0, result)
}

func TestEvaluateExpression_Subtraction_Negative_Result(t *testing.T) {
	ctx := map[string]interface{}{"credits": 5.0}
	result, err := evaluators.EvaluateExpression("credits - 10", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, -5.0, result)
}

// ============================================================================
// Expression Evaluator Tests - Error Cases
// ============================================================================

func TestEvaluateExpression_InvalidFormat_TooFewParts(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits +", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported expression format")
}

func TestEvaluateExpression_InvalidFormat_TooManyParts(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + 10 + 5", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported expression format")
}

func TestEvaluateExpression_FieldNotFound(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("nonexistent + 10", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not found in context")
}

func TestEvaluateExpression_NonNumericField(t *testing.T) {
	ctx := map[string]interface{}{"status": "active"}
	result, err := evaluators.EvaluateExpression("status + 10", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "is not a number")
}

func TestEvaluateExpression_InvalidOperand_NotANumber(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + notanumber", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid operand")
}

func TestEvaluateExpression_UnsupportedOperator(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits * 2", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported operator")
}

func TestEvaluateExpression_UnsupportedOperator_Division(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits / 3", ctx)
	
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported operator")
}

// ============================================================================
// Expression Evaluator Tests - Decimal Numbers
// ============================================================================

func TestEvaluateExpression_DecimalOperand(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateExpression("credits + 2.5", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 17.5, result)
}

func TestEvaluateExpression_DecimalResult(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.5}
	result, err := evaluators.EvaluateExpression("credits - 0.5", ctx)
	
	assert.NoError(t, err)
	assert.Equal(t, 15.0, result)
}
