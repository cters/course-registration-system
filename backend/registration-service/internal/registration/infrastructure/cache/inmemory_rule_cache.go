package cache

import (
	"encoding/json"
	"sync"
	"sync/atomic"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
)

var _ port.RuleCache = (*InMemoryRuleCache)(nil)

type InMemoryRuleCache struct {
	mu       sync.RWMutex
	items    map[string]json.RawMessage
	loaded   atomic.Bool // true after rules have been loaded (gRPC or JSON file)
	onUpdate func()      // optional callback invoked after ReplaceAll (e.g. invalidate Decision cache)
}

// NewInMemoryRuleCache creates a new empty rule cache.
func NewInMemoryRuleCache() *InMemoryRuleCache {
	return &InMemoryRuleCache{
		items: make(map[string]json.RawMessage),
	}
}

// SetOnUpdate registers a callback invoked after ReplaceAll.
func (c *InMemoryRuleCache) SetOnUpdate(fn func()) {
	c.onUpdate = fn
}

func (c *InMemoryRuleCache) Get(decisionKey string) (json.RawMessage, bool) {
	c.mu.RLock()
	payload, ok := c.items[decisionKey]
	c.mu.RUnlock()
	return payload, ok
}

func (c *InMemoryRuleCache) GetAll() map[string]json.RawMessage {
	c.mu.RLock()
	defer c.mu.RUnlock()

	snapshot := make(map[string]json.RawMessage, len(c.items))
	for k, v := range c.items {
		snapshot[k] = v
	}
	return snapshot
}

func (c *InMemoryRuleCache) ReplaceAll(newItems map[string]json.RawMessage) {
	if newItems == nil {
		newItems = make(map[string]json.RawMessage)
	}
	c.mu.Lock()
	c.items = newItems
	c.mu.Unlock()
	if c.onUpdate != nil {
		c.onUpdate()
	}
}

// IsLoaded returns true if rules have been successfully loaded into the cache.
func (c *InMemoryRuleCache) IsLoaded() bool {
	return c.loaded.Load()
}

// MarkLoaded marks the cache as having been successfully loaded.
func (c *InMemoryRuleCache) MarkLoaded() {
	c.loaded.Store(true)
}

// Len returns the number of cached items. Useful for metrics/debugging.
func (c *InMemoryRuleCache) Len() int {
	c.mu.RLock()
	n := len(c.items)
	c.mu.RUnlock()
	return n
}
