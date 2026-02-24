// Package ruleengine provides a minimal Zen Engine wrapper for local JDM evaluation.
// It wraps github.com/gorules/zen-go to execute decision payloads in-process
// without any network calls.
package ruleengine

import (
	"context"
	"encoding/json"
	"fmt"

	zen "github.com/gorules/zen-go"
)

type ZenEngine struct {
	engine zen.Engine
}

func NewZenEngine() *ZenEngine {
	return &ZenEngine{
		engine: zen.NewEngine(zen.EngineConfig{}),
	}
}

func (z *ZenEngine) Evaluate(_ context.Context, payload json.RawMessage, input map[string]interface{}) (map[string]interface{}, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("zen: empty payload")
	}

	decision, err := z.engine.CreateDecision([]byte(payload))
	if err != nil {
		return nil, fmt.Errorf("zen: create decision: %w", err)
	}
	defer decision.Dispose()

	response, err := decision.Evaluate(input)
	if err != nil {
		return nil, fmt.Errorf("zen: evaluate: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(response.Result, &result); err != nil {
		return nil, fmt.Errorf("zen: unmarshal result: %w", err)
	}

	return result, nil
}

func (z *ZenEngine) ValidatePayload(payload json.RawMessage) error {
	if len(payload) == 0 {
		return fmt.Errorf("zen: empty payload")
	}

	decision, err := z.engine.CreateDecision([]byte(payload))
	if err != nil {
		return fmt.Errorf("zen: invalid payload: %w", err)
	}
	decision.Dispose()
	return nil
}

func (z *ZenEngine) Dispose() {
	z.engine.Dispose()
}
