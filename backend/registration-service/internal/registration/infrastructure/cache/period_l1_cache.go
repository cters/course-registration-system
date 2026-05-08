package cache

import (
	"container/list"
	"sync"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

// periodL1Cache is a concurrency-safe LRU cache that holds the N most recently
// accessed RegistrationPeriods entries in process memory (L1).
// Redis acts as L2; the DB is the source of truth.
type periodL1Cache struct {
	mu       sync.RWMutex
	capacity int
	items    map[int32]*list.Element // periodID → list element
	order    *list.List              // front = most-recently used
}

type periodL1Entry struct {
	periodID int32
	value    *entity.RegistrationPeriods
}

func newPeriodL1Cache(capacity int) *periodL1Cache {
	return &periodL1Cache{
		capacity: capacity,
		items:    make(map[int32]*list.Element, capacity),
		order:    list.New(),
	}
}

// Get returns the cached period and true on hit, or nil and false on miss.
// A hit promotes the entry to the front (most-recently used).
func (c *periodL1Cache) Get(periodID int32) (*entity.RegistrationPeriods, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[periodID]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(elem)
	return elem.Value.(*periodL1Entry).value, true
}

// Put inserts or updates an entry. If the cache is at capacity the least-
// recently used entry is evicted.
func (c *periodL1Cache) Put(periodID int32, value *entity.RegistrationPeriods) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[periodID]; ok {
		// Update existing entry and promote.
		elem.Value.(*periodL1Entry).value = value
		c.order.MoveToFront(elem)
		return
	}

	// Evict LRU if at capacity.
	if c.order.Len() >= c.capacity {
		back := c.order.Back()
		if back != nil {
			evicted := c.order.Remove(back).(*periodL1Entry)
			delete(c.items, evicted.periodID)
		}
	}

	elem := c.order.PushFront(&periodL1Entry{periodID: periodID, value: value})
	c.items[periodID] = elem
}

// Invalidate removes a single entry (called when a period is mutated).
func (c *periodL1Cache) Invalidate(periodID int32) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[periodID]; ok {
		c.order.Remove(elem)
		delete(c.items, periodID)
	}
}

// InvalidateAll clears the entire L1 cache.
func (c *periodL1Cache) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[int32]*list.Element, c.capacity)
	c.order.Init()
}
