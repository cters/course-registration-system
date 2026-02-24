package cache

import (
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Basic Operations
// ============================================================================

func TestInMemoryRuleCache_NewCacheIsEmpty(t *testing.T) {
	c := NewInMemoryRuleCache()
	assert.Equal(t, 0, c.Len())
	assert.Empty(t, c.GetAll())
}

func TestInMemoryRuleCache_GetMissReturnsNilFalse(t *testing.T) {
	c := NewInMemoryRuleCache()
	payload, ok := c.Get("nonexistent")
	assert.False(t, ok)
	assert.Nil(t, payload)
}

func TestInMemoryRuleCache_ReplaceAllAndGet(t *testing.T) {
	c := NewInMemoryRuleCache()

	items := map[string]json.RawMessage{
		"enroll":   json.RawMessage(`{"decision":"ALLOW"}`),
		"withdraw": json.RawMessage(`{"decision":"DENY","reasons":["too late"]}`),
	}
	c.ReplaceAll(items)

	assert.Equal(t, 2, c.Len())

	payload, ok := c.Get("enroll")
	require.True(t, ok)
	assert.JSONEq(t, `{"decision":"ALLOW"}`, string(payload))

	payload, ok = c.Get("withdraw")
	require.True(t, ok)
	assert.Contains(t, string(payload), "too late")
}

func TestInMemoryRuleCache_ReplaceAllOverwritesPrevious(t *testing.T) {
	c := NewInMemoryRuleCache()

	// First load
	c.ReplaceAll(map[string]json.RawMessage{
		"enroll": json.RawMessage(`{"v":1}`),
		"old":    json.RawMessage(`{"v":1}`),
	})
	assert.Equal(t, 2, c.Len())

	// Second load — "old" key should disappear
	c.ReplaceAll(map[string]json.RawMessage{
		"enroll": json.RawMessage(`{"v":2}`),
		"new":    json.RawMessage(`{"v":2}`),
	})
	assert.Equal(t, 2, c.Len())

	_, ok := c.Get("old")
	assert.False(t, ok, "old key should be gone after ReplaceAll")

	payload, ok := c.Get("enroll")
	require.True(t, ok)
	assert.JSONEq(t, `{"v":2}`, string(payload))

	_, ok = c.Get("new")
	assert.True(t, ok)
}

func TestInMemoryRuleCache_ReplaceAllWithNilClearsCache(t *testing.T) {
	c := NewInMemoryRuleCache()
	c.ReplaceAll(map[string]json.RawMessage{"k": json.RawMessage(`{}`)})
	assert.Equal(t, 1, c.Len())

	c.ReplaceAll(nil)
	assert.Equal(t, 0, c.Len())

	// Should still be functional after nil replace
	_, ok := c.Get("k")
	assert.False(t, ok)
}

func TestInMemoryRuleCache_GetAllReturnsSnapshot(t *testing.T) {
	c := NewInMemoryRuleCache()
	c.ReplaceAll(map[string]json.RawMessage{
		"a": json.RawMessage(`{"x":1}`),
		"b": json.RawMessage(`{"x":2}`),
	})

	snapshot := c.GetAll()
	assert.Len(t, snapshot, 2)

	// Mutating snapshot should NOT affect cache
	snapshot["c"] = json.RawMessage(`{"x":3}`)
	assert.Equal(t, 2, c.Len(), "cache should be unaffected by snapshot mutation")
}

// ============================================================================
// Concurrency Tests (run with -race flag)
// ============================================================================

func TestInMemoryRuleCache_ConcurrentReadsNoRace(t *testing.T) {
	c := NewInMemoryRuleCache()
	c.ReplaceAll(map[string]json.RawMessage{
		"enroll": json.RawMessage(`{"decision":"ALLOW"}`),
	})

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				payload, ok := c.Get("enroll")
				if ok {
					_ = string(payload)
				}
				_ = c.GetAll()
				_ = c.Len()
			}
		}()
	}
	wg.Wait()
}

func TestInMemoryRuleCache_HotSwapWhileReadsInFlight(t *testing.T) {
	// This is the critical test: writers replace the entire cache
	// while readers are actively reading. No deadlocks, no data races.
	c := NewInMemoryRuleCache()

	// Pre-populate
	c.ReplaceAll(map[string]json.RawMessage{
		"enroll": json.RawMessage(`{"version":0}`),
	})

	var (
		wg         sync.WaitGroup
		readCount  atomic.Int64
		writeCount atomic.Int64
		stop       = make(chan struct{})
	)

	// Spawn 50 concurrent readers
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					payload, ok := c.Get("enroll")
					if ok {
						// Verify payload is valid JSON
						var m map[string]interface{}
						if err := json.Unmarshal(payload, &m); err != nil {
							t.Errorf("corrupted payload: %s", string(payload))
							return
						}
					}
					readCount.Add(1)
				}
			}
		}()
	}

	// Spawn 5 concurrent writers doing hot-swap
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			for v := 0; v < 100; v++ {
				select {
				case <-stop:
					return
				default:
					newItems := map[string]json.RawMessage{
						"enroll": json.RawMessage(fmt.Sprintf(`{"version":%d}`, v)),
					}
					c.ReplaceAll(newItems)
					writeCount.Add(1)
				}
			}
		}(i)
	}

	// Let it run for a bit
	time.Sleep(200 * time.Millisecond)
	close(stop)
	wg.Wait()

	t.Logf("Completed: %d reads, %d writes — no deadlocks, no races", readCount.Load(), writeCount.Load())
	assert.True(t, readCount.Load() > 0)
	assert.True(t, writeCount.Load() > 0)
}

func TestInMemoryRuleCache_ConcurrentReplaceAllNoDeadlock(t *testing.T) {
	c := NewInMemoryRuleCache()

	var wg sync.WaitGroup
	// Multiple goroutines all calling ReplaceAll concurrently
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				c.ReplaceAll(map[string]json.RawMessage{
					"rule": json.RawMessage(`{"writer":` + intToStr(id) + `}`),
				})
			}
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success — no deadlock
	case <-time.After(5 * time.Second):
		t.Fatal("DEADLOCK detected: concurrent ReplaceAll did not complete in 5s")
	}
}

func TestInMemoryRuleCache_ReadDuringWriteSeesConsistentState(t *testing.T) {
	// Verify that GetAll returns either the old complete map or the new complete map,
	// never a mix of old and new entries.
	c := NewInMemoryRuleCache()

	setA := map[string]json.RawMessage{
		"rule1": json.RawMessage(`{"set":"A"}`),
		"rule2": json.RawMessage(`{"set":"A"}`),
	}
	setB := map[string]json.RawMessage{
		"rule1": json.RawMessage(`{"set":"B"}`),
		"rule2": json.RawMessage(`{"set":"B"}`),
	}

	c.ReplaceAll(setA)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Reader verifies consistency
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				all := c.GetAll()
				if len(all) == 2 {
					// Both entries must be from the same set
					var r1Set, r2Set string
					var m map[string]interface{}
					if err := json.Unmarshal(all["rule1"], &m); err == nil {
						r1Set, _ = m["set"].(string)
					}
					if err := json.Unmarshal(all["rule2"], &m); err == nil {
						r2Set, _ = m["set"].(string)
					}
					if r1Set != "" && r2Set != "" {
						assert.Equal(t, r1Set, r2Set, "inconsistent cache state: rule1=%s rule2=%s", r1Set, r2Set)
					}
				}
			}
		}
	}()

	// Writer toggles between setA and setB
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			if i%2 == 0 {
				c.ReplaceAll(setB)
			} else {
				c.ReplaceAll(setA)
			}
		}
		close(stop)
	}()

	wg.Wait()
}

// ============================================================================
// Helpers
// ============================================================================

func intToStr(i int) string {
	return fmt.Sprintf("%d", i)
}
