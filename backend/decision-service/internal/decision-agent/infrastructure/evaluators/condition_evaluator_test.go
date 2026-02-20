package evaluators_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/evaluators"
)

// ============================================================================
// Condition Evaluator Tests - Greater Than
// ============================================================================

func TestEvaluateCondition_GreaterThan_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits > 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_GreaterThan_False(t *testing.T) {
	ctx := map[string]interface{}{"credits": 5.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits > 10")
	
	assert.NoError(t, err)
	assert.False(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Less Than
// ============================================================================

func TestEvaluateCondition_LessThan_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 5.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits < 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_LessThan_False(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits < 10")
	
	assert.NoError(t, err)
	assert.False(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Greater Than or Equal
// ============================================================================

func TestEvaluateCondition_GreaterThanOrEqual_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits >= 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_GreaterThanOrEqual_BoundaryEqual(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits >= 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Less Than or Equal
// ============================================================================

func TestEvaluateCondition_LessThanOrEqual_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 5.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits <= 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_LessThanOrEqual_BoundaryEqual(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits <= 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Equality
// ============================================================================

func TestEvaluateCondition_Equals_Numeric_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits == 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_Equals_Numeric_False(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits == 10")
	
	assert.NoError(t, err)
	assert.False(t, result)
}

func TestEvaluateCondition_Equals_String_True(t *testing.T) {
	ctx := map[string]interface{}{"status": "active"}
	result, err := evaluators.EvaluateCondition(ctx, "status == active")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_Equals_String_False(t *testing.T) {
	ctx := map[string]interface{}{"status": "inactive"}
	result, err := evaluators.EvaluateCondition(ctx, "status == active")
	
	assert.NoError(t, err)
	assert.False(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Not Equal
// ============================================================================

func TestEvaluateCondition_NotEquals_Numeric_True(t *testing.T) {
	ctx := map[string]interface{}{"credits": 15.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits != 10")
	
	assert.NoError(t, err)
	assert.True(t, result)
}

func TestEvaluateCondition_NotEquals_Numeric_False(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits != 10")
	
	assert.NoError(t, err)
	assert.False(t, result)
}

// ============================================================================
// Condition Evaluator Tests - Error Cases
// ============================================================================

func TestEvaluateCondition_FieldNotFound_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "nonexistent > 5")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "not found in context")
}

func TestEvaluateCondition_InvalidFormat_TooFewParts_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits >")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "unsupported condition format")
}

func TestEvaluateCondition_InvalidFormat_TooManyParts_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits > 10 extra")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "unsupported condition format")
}

func TestEvaluateCondition_UnsupportedOperator_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits % 10")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "unsupported operator")
}

func TestEvaluateCondition_NonNumericField_WithNumericOperator_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"status": "active"}
	result, err := evaluators.EvaluateCondition(ctx, "status > 10")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "is not a number")
}

func TestEvaluateCondition_InvalidNumber_ShouldReturnError(t *testing.T) {
	ctx := map[string]interface{}{"credits": 10.0}
	result, err := evaluators.EvaluateCondition(ctx, "credits > notanumber")
	
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "invalid number")
}
