package ruleengine

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"
)

type RuleEvaluator struct {
	engine *ZenEngine
	cache  port.RuleCache
}

// NewRuleEvaluator creates a new adapter that binds a RuleCache to a ZenEngine.
func NewRuleEvaluator(engine *ZenEngine, cache port.RuleCache) *RuleEvaluator {
	return &RuleEvaluator{
		engine: engine,
		cache:  cache,
	}
}


func (r *RuleEvaluator) Evaluate(ctx context.Context, decisionKey string, input map[string]interface{}) (map[string]interface{}, error) {
	payload, ok := r.cache.Get(decisionKey)
	if !ok {
		return nil, fmt.Errorf("rule %q not found in cache", decisionKey)
	}

	return r.engine.Evaluate(ctx, payload, input)
}

func (r *RuleEvaluator) EvaluateAll(ctx context.Context, input map[string]interface{}) ([]DecisionResult, error) {
	allPayloads := r.cache.GetAll()
	if len(allPayloads) == 0 {
		return nil, nil // No rules cached — nothing to evaluate
	}

	results := make([]DecisionResult, 0, len(allPayloads))
	for key, payload := range allPayloads {
		output, err := r.engine.Evaluate(ctx, payload, input)
		if err != nil {
			results = append(results, DecisionResult{
				DecisionKey: key,
				Success:     false,
				Error:       err.Error(),
			})
			continue
		}
		results = append(results, DecisionResult{
			DecisionKey: key,
			Success:     true,
			Output:      output,
		})
	}

	return results, nil
}

func (r *RuleEvaluator) EvaluateByKey(ctx context.Context, decisionKey string, input map[string]interface{}) (*DecisionResult, error) {
	payload, ok := r.cache.Get(decisionKey)
	if !ok {
		// No rule for this key — return nil (not an error, just no rule to evaluate)
		return nil, nil
	}

	output, err := r.engine.Evaluate(ctx, payload, input)
	if err != nil {
		return &DecisionResult{
			DecisionKey: decisionKey,
			Success:     false,
			Error:       err.Error(),
		}, fmt.Errorf("evaluate decision %q: %w", decisionKey, err)
	}

	return &DecisionResult{
		DecisionKey: decisionKey,
		Success:     true,
		Output:      output,
	}, nil
}

// DecisionResult holds the output of a single decision evaluation.
type DecisionResult struct {
	DecisionKey string
	Success     bool
	Output      map[string]interface{}
	Error       string
}

// GetString extracts a string field from the output.
func (d *DecisionResult) GetString(field string) string {
	if d.Output == nil {
		return ""
	}
	v, ok := d.Output[field]
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

// GetStringSlice extracts a string slice field from the output.
func (d *DecisionResult) GetStringSlice(field string) []string {
	if d.Output == nil {
		return nil
	}
	v, ok := d.Output[field]
	if !ok {
		return nil
	}

	switch arr := v.(type) {
	case []interface{}:
		result := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	case []string:
		return arr
	default:
		// Try JSON unmarshal as fallback
		raw, err := serialization.JSON.Marshal(v)
		if err != nil {
			return nil
		}
		var strs []string
		if serialization.JSON.Unmarshal(raw, &strs) == nil {
			return strs
		}
		return nil
	}
}
