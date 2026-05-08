package ruleengine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"

	zen "github.com/gorules/zen-go"
)

// decisionCache holds an immutable snapshot of cached Decision objects.
// Swapped atomically so Evaluate never races with InvalidateCache.
type decisionCache struct {
	mu    sync.Mutex
	items map[string]zen.Decision
}

type ZenEngine struct {
	engine zen.Engine
	cache  atomic.Pointer[decisionCache] // swapped atomically on invalidation
}

func NewZenEngine() *ZenEngine {
	z := &ZenEngine{
		engine: zen.NewEngine(zen.EngineConfig{}),
	}
	z.cache.Store(&decisionCache{items: make(map[string]zen.Decision)})
	return z
}

// payloadKey returns a cache key for the given payload.
func payloadKey(payload []byte) string {
	h := sha256.Sum256(payload)
	return string(h[:])
}

// getOrCreateDecision returns a cached Decision or creates (and caches) a new one.
// The Decision object is safe for concurrent Evaluate calls (const pointer in C).
func (z *ZenEngine) getOrCreateDecision(payload []byte) (zen.Decision, error) {
	key := payloadKey(payload)
	c := z.cache.Load()

	c.mu.Lock()
	if d, ok := c.items[key]; ok {
		c.mu.Unlock()
		return d, nil
	}

	// Create decision under lock
	d, err := z.engine.CreateDecision(payload)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	c.items[key] = d
	c.mu.Unlock()
	return d, nil
}

// InvalidateCache atomically replaces the decision cache
func (z *ZenEngine) InvalidateCache() {
	z.cache.Store(&decisionCache{items: make(map[string]zen.Decision)})
}

func (z *ZenEngine) Evaluate(_ context.Context, payload json.RawMessage, input map[string]interface{}) (map[string]interface{}, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("zen: empty payload")
	}

	decision, err := z.getOrCreateDecision([]byte(payload))
	if err != nil {
		return nil, fmt.Errorf("zen: create decision: %w", err)
	}
	// Do NOT Dispose — the decision is cached and reused across requests.

	response, err := decision.Evaluate(input)
	if err != nil {
		return nil, fmt.Errorf("zen: evaluate: %w", err)
	}

	var result map[string]interface{}
	if err := serialization.JSON.Unmarshal(response.Result, &result); err != nil {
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
	z.InvalidateCache()
	z.engine.Dispose()
}
