package ruleengine

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// ZenEngine Tests
// ============================================================================

// sampleJDMPayload returns a minimal valid JDM decision table payload.
// Uses expressionNode + decisionTableNode (the actual production format).
//
// Logic:
//   - expressionNode computes: total_registered_credits = registered_credits + subject_credits
//   - decisionTableNode checks: if total_registered_credits <= 21 → decision=ALLOW
//   - Otherwise → decision=DENY (no matching row in first-hit table → passthrough with no output set)
//
// For "banned" test: we use student_type == "banned" → DENY row in decision table.
func sampleJDMPayload() json.RawMessage {
	return json.RawMessage(`{
		"nodes": [
			{
				"id": "input1",
				"name": "request",
				"type": "inputNode",
				"content": {"schema": ""},
				"position": {"x": 0, "y": 0}
			},
			{
				"id": "output1",
				"name": "response",
				"type": "outputNode",
				"content": {"schema": ""},
				"position": {"x": 600, "y": 0}
			},
			{
				"id": "dt1",
				"name": "Check Student Type",
				"type": "decisionTableNode",
				"content": {
					"hitPolicy": "first",
					"rules": [
						{
							"_id": "r1",
							"col-input-1": "\"banned\"",
							"col-output-1": "\"DENY\"",
							"col-output-2": "\"Student is banned\""
						},
						{
							"_id": "r2",
							"col-input-1": "",
							"col-output-1": "\"ALLOW\"",
							"col-output-2": "\"\""
						}
					],
					"inputs": [
						{"id": "col-input-1", "name": "Student Type", "field": "student_type"}
					],
					"outputs": [
						{"id": "col-output-1", "name": "Decision", "field": "decision"},
						{"id": "col-output-2", "name": "Reason", "field": "reason"}
					],
					"passThrough": true,
					"executionMode": "single"
				},
				"position": {"x": 300, "y": 0}
			}
		],
		"edges": [
			{"id": "e1", "type": "edge", "sourceId": "input1", "targetId": "dt1"},
			{"id": "e2", "type": "edge", "sourceId": "dt1", "targetId": "output1"}
		]
	}`)
}

func TestZenEngine_NewEngine(t *testing.T) {
	engine := NewZenEngine()
	require.NotNil(t, engine)
	require.NotNil(t, engine.engine)
}

func TestZenEngine_EvaluateEmptyPayload(t *testing.T) {
	engine := NewZenEngine()
	_, err := engine.Evaluate(context.Background(), nil, map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty payload")
}

func TestZenEngine_EvaluateInvalidJSON(t *testing.T) {
	engine := NewZenEngine()
	_, err := engine.Evaluate(context.Background(), json.RawMessage(`not json`), map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "create decision")
}

func TestZenEngine_EvaluateValidPayload(t *testing.T) {
	engine := NewZenEngine()
	payload := sampleJDMPayload()

	result, err := engine.Evaluate(context.Background(), payload, map[string]interface{}{
		"student_type": "regular",
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	decision, ok := result["decision"]
	require.True(t, ok, "result should contain 'decision' field")
	assert.Equal(t, "ALLOW", decision)
}

func TestZenEngine_EvaluateDenyCase(t *testing.T) {
	engine := NewZenEngine()
	payload := sampleJDMPayload()

	result, err := engine.Evaluate(context.Background(), payload, map[string]interface{}{
		"student_type": "banned",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "DENY", result["decision"])
}

func TestZenEngine_ValidatePayload_Valid(t *testing.T) {
	engine := NewZenEngine()
	err := engine.ValidatePayload(sampleJDMPayload())
	assert.NoError(t, err)
}

func TestZenEngine_ValidatePayload_Empty(t *testing.T) {
	engine := NewZenEngine()
	err := engine.ValidatePayload(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty payload")
}

func TestZenEngine_ValidatePayload_Invalid(t *testing.T) {
	engine := NewZenEngine()
	err := engine.ValidatePayload(json.RawMessage(`{invalid`))
	assert.Error(t, err)
}

func TestZenEngine_ConcurrentEvaluations(t *testing.T) {
	engine := NewZenEngine()
	payload := sampleJDMPayload()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				result, err := engine.Evaluate(context.Background(), payload, map[string]interface{}{
					"student_type": "regular",
				})
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, "ALLOW", result["decision"])
				}
			}
		}()
	}
	wg.Wait()
}

// ============================================================================
// RuleEvaluator Tests (adapter: ZenEngine + RuleCache)
// ============================================================================

// mockRuleCache is a minimal RuleCache for testing
type mockRuleCache struct {
	items  map[string]json.RawMessage
	loaded bool
}

func (m *mockRuleCache) Get(key string) (json.RawMessage, bool) {
	v, ok := m.items[key]
	return v, ok
}

func (m *mockRuleCache) GetAll() map[string]json.RawMessage {
	cp := make(map[string]json.RawMessage, len(m.items))
	for k, v := range m.items {
		cp[k] = v
	}
	return cp
}

func (m *mockRuleCache) ReplaceAll(newItems map[string]json.RawMessage) {
	m.items = newItems
}

func (m *mockRuleCache) IsLoaded() bool {
	return m.loaded
}

func (m *mockRuleCache) MarkLoaded() {
	m.loaded = true
}

func TestRuleEvaluator_EvaluateKeyNotFound(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{}}
	evaluator := NewRuleEvaluator(engine, cache)

	_, err := evaluator.Evaluate(context.Background(), "nonexistent", map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found in cache")
}

func TestRuleEvaluator_EvaluateSuccess(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{
		"enroll": sampleJDMPayload(),
	}}
	evaluator := NewRuleEvaluator(engine, cache)

	result, err := evaluator.Evaluate(context.Background(), "enroll", map[string]interface{}{
		"student_type": "regular",
	})
	require.NoError(t, err)
	assert.Equal(t, "ALLOW", result["decision"])
}

func TestRuleEvaluator_EvaluateByKey_NotFound(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{}}
	evaluator := NewRuleEvaluator(engine, cache)

	result, err := evaluator.EvaluateByKey(context.Background(), "missing", map[string]interface{}{})
	assert.NoError(t, err)
	assert.Nil(t, result, "should return nil when key not found (not an error)")
}

func TestRuleEvaluator_EvaluateByKey_Success(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{
		"enroll": sampleJDMPayload(),
	}}
	evaluator := NewRuleEvaluator(engine, cache)

	result, err := evaluator.EvaluateByKey(context.Background(), "enroll", map[string]interface{}{
		"student_type": "banned",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	assert.Equal(t, "DENY", result.GetString("decision"))
	assert.Equal(t, "Student is banned", result.GetString("reason"))
}

func TestRuleEvaluator_EvaluateByKey_InvalidPayload(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{
		"broken": json.RawMessage(`not valid json`),
	}}
	evaluator := NewRuleEvaluator(engine, cache)

	result, err := evaluator.EvaluateByKey(context.Background(), "broken", map[string]interface{}{})
	assert.Error(t, err, "should error on invalid payload")
	assert.NotNil(t, result)
	assert.False(t, result.Success)
}

func TestRuleEvaluator_EvaluateAll_EmptyCache(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{}}
	evaluator := NewRuleEvaluator(engine, cache)

	results, err := evaluator.EvaluateAll(context.Background(), map[string]interface{}{})
	assert.NoError(t, err)
	assert.Nil(t, results)
}

func TestRuleEvaluator_EvaluateAll_MultipleRules(t *testing.T) {
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{
		"enroll":   sampleJDMPayload(),
		"withdraw": sampleJDMPayload(),
	}}
	evaluator := NewRuleEvaluator(engine, cache)

	results, err := evaluator.EvaluateAll(context.Background(), map[string]interface{}{
		"student_type": "regular",
	})
	require.NoError(t, err)
	assert.Len(t, results, 2)
	for _, r := range results {
		assert.True(t, r.Success)
		assert.Equal(t, "ALLOW", r.GetString("decision"))
	}
}

func TestRuleEvaluator_WorksWithoutDecisionService(t *testing.T) {
	// This test proves that evaluation works entirely offline —
	// no Decision Service needed as long as cache has payloads.
	engine := NewZenEngine()
	cache := &mockRuleCache{items: map[string]json.RawMessage{
		"enroll": sampleJDMPayload(),
	}}
	evaluator := NewRuleEvaluator(engine, cache)

	// Evaluate multiple times — all in-process, no network
	for i := 0; i < 100; i++ {
		result, err := evaluator.Evaluate(context.Background(), "enroll", map[string]interface{}{
			"student_type": "regular",
		})
		require.NoError(t, err)
		assert.Equal(t, "ALLOW", result["decision"])
	}
}

// ============================================================================
// DecisionResult helpers
// ============================================================================

func TestDecisionResult_GetString(t *testing.T) {
	r := &DecisionResult{
		Output: map[string]interface{}{
			"decision": "DENY",
			"number":   42,
		},
	}
	assert.Equal(t, "DENY", r.GetString("decision"))
	assert.Equal(t, "", r.GetString("missing"))
	assert.Equal(t, "", r.GetString("number")) // not a string
}

func TestDecisionResult_GetStringSlice(t *testing.T) {
	r := &DecisionResult{
		Output: map[string]interface{}{
			"reasons": []interface{}{"reason1", "reason2"},
		},
	}
	assert.Equal(t, []string{"reason1", "reason2"}, r.GetStringSlice("reasons"))
	assert.Nil(t, r.GetStringSlice("missing"))
}

func TestDecisionResult_GetStringSlice_NilOutput(t *testing.T) {
	r := &DecisionResult{Output: nil}
	assert.Nil(t, r.GetStringSlice("anything"))
}
