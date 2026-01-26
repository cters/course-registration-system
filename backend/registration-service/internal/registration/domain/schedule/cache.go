package schedule

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// ============================================================================
// Schedule Cache - Two-Level Caching for Schedule Bitsets
// ============================================================================
//
// ARCHITECTURE:
// Level 1: In-memory cache (per instance, fast, short TTL)
// Level 2: Redis cache (shared across instances, longer TTL)
//
// CACHE KEY FORMAT:
// schedule:class:{class_id} → serialized ScheduleBitset
//
// CACHE STRATEGY:
// 1. Check L1 (in-memory)
// 2. If miss, check L2 (Redis)
// 3. If miss, fetch via gRPC and populate both levels
//
// INVALIDATION:
// - TTL-based expiration
// - Future: Event-driven invalidation when schedule changes

// CacheConfig holds cache configuration
type CacheConfig struct {
	// L1 (in-memory) settings
	L1MaxSize int           // Maximum entries in L1 cache
	L1TTL     time.Duration // TTL for L1 entries

	// L2 (Redis) settings
	L2TTL time.Duration // TTL for L2 entries

	// L2 is optional - if nil, only L1 is used
	EnableL2 bool
}

// DefaultCacheConfig returns sensible defaults for production
func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		L1MaxSize: 10000,              // 10k entries
		L1TTL:     2 * time.Minute,    // Short TTL for L1
		L2TTL:     10 * time.Minute,   // Longer TTL for L2
		EnableL2:  true,
	}
}

// ============================================================================
// L1 Cache - In-Memory with LRU-like behavior
// ============================================================================

type l1CacheEntry struct {
	bitset    *ScheduleBitset
	expiresAt time.Time
}

type l1Cache struct {
	mu      sync.RWMutex
	entries map[int32]*l1CacheEntry
	maxSize int
	ttl     time.Duration
}

func newL1Cache(maxSize int, ttl time.Duration) *l1Cache {
	return &l1Cache{
		entries: make(map[int32]*l1CacheEntry, maxSize),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

func (c *l1Cache) Get(classID int32) (*ScheduleBitset, bool) {
	c.mu.RLock()
	entry, exists := c.entries[classID]
	c.mu.RUnlock()

	if !exists {
		return nil, false
	}

	// Check expiration
	if time.Now().After(entry.expiresAt) {
		c.Delete(classID)
		return nil, false
	}

	return entry.bitset, true
}

func (c *l1Cache) Set(classID int32, bitset *ScheduleBitset) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Simple eviction: if at capacity, remove oldest entries
	if len(c.entries) >= c.maxSize {
		c.evictExpired()
		// If still at capacity, remove 10% of entries
		if len(c.entries) >= c.maxSize {
			c.evictOldest(c.maxSize / 10)
		}
	}

	c.entries[classID] = &l1CacheEntry{
		bitset:    bitset,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *l1Cache) Delete(classID int32) {
	c.mu.Lock()
	delete(c.entries, classID)
	c.mu.Unlock()
}

func (c *l1Cache) evictExpired() {
	now := time.Now()
	for id, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, id)
		}
	}
}

func (c *l1Cache) evictOldest(count int) {
	// Simple approach: just delete first N entries
	deleted := 0
	for id := range c.entries {
		if deleted >= count {
			break
		}
		delete(c.entries, id)
		deleted++
	}
}

// GetMulti retrieves multiple bitsets at once
func (c *l1Cache) GetMulti(classIDs []int32) (map[int32]*ScheduleBitset, []int32) {
	found := make(map[int32]*ScheduleBitset)
	var missing []int32

	c.mu.RLock()
	now := time.Now()
	for _, id := range classIDs {
		entry, exists := c.entries[id]
		if exists && now.Before(entry.expiresAt) {
			found[id] = entry.bitset
		} else {
			missing = append(missing, id)
		}
	}
	c.mu.RUnlock()

	return found, missing
}

// SetMulti stores multiple bitsets at once
func (c *l1Cache) SetMulti(bitsets map[int32]*ScheduleBitset) {
	c.mu.Lock()
	defer c.mu.Unlock()

	expiresAt := time.Now().Add(c.ttl)
	for id, bitset := range bitsets {
		c.entries[id] = &l1CacheEntry{
			bitset:    bitset,
			expiresAt: expiresAt,
		}
	}
}

// ============================================================================
// L2 Cache Interface - Redis Abstraction
// ============================================================================

// RedisClient is an interface for Redis operations
// This allows for easy mocking in tests
type RedisClient interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	MGet(ctx context.Context, keys []string) ([][]byte, error)
	MSet(ctx context.Context, items map[string][]byte, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
}

// ============================================================================
// Schedule Cache - Main Cache Implementation
// ============================================================================

// ScheduleCache provides two-level caching for schedule bitsets
type ScheduleCache struct {
	l1     *l1Cache
	l2     RedisClient
	config CacheConfig
}

// NewScheduleCache creates a new schedule cache
func NewScheduleCache(config CacheConfig, redisClient RedisClient) *ScheduleCache {
	return &ScheduleCache{
		l1:     newL1Cache(config.L1MaxSize, config.L1TTL),
		l2:     redisClient,
		config: config,
	}
}

// Get retrieves a schedule bitset from cache
// Returns nil if not found in any cache level
func (c *ScheduleCache) Get(ctx context.Context, classID int32) (*ScheduleBitset, bool) {
	// Try L1 first
	if bitset, found := c.l1.Get(classID); found {
		return bitset, true
	}

	// Try L2 if enabled
	if c.config.EnableL2 && c.l2 != nil {
		key := c.makeKey(classID)
		data, err := c.l2.Get(ctx, key)
		if err == nil && len(data) > 0 {
			bitset := c.deserialize(data, classID)
			if bitset != nil {
				// Populate L1 with L2 data
				c.l1.Set(classID, bitset)
				return bitset, true
			}
		}
	}

	return nil, false
}

// Set stores a schedule bitset in cache
func (c *ScheduleCache) Set(ctx context.Context, classID int32, bitset *ScheduleBitset) {
	// Always set in L1
	c.l1.Set(classID, bitset)

	// Set in L2 if enabled
	if c.config.EnableL2 && c.l2 != nil {
		key := c.makeKey(classID)
		data := c.serialize(bitset)
		_ = c.l2.Set(ctx, key, data, c.config.L2TTL)
	}
}

// GetMulti retrieves multiple bitsets efficiently
func (c *ScheduleCache) GetMulti(ctx context.Context, classIDs []int32) (map[int32]*ScheduleBitset, []int32) {
	// Try L1 first
	found, missing := c.l1.GetMulti(classIDs)

	if len(missing) == 0 {
		return found, nil
	}

	// Try L2 for missing entries
	if c.config.EnableL2 && c.l2 != nil && len(missing) > 0 {
		keys := make([]string, len(missing))
		for i, id := range missing {
			keys[i] = c.makeKey(id)
		}

		data, err := c.l2.MGet(ctx, keys)
		if err == nil {
			l1Updates := make(map[int32]*ScheduleBitset)
			var stillMissing []int32

			for i, d := range data {
				classID := missing[i]
				if len(d) > 0 {
					bitset := c.deserialize(d, classID)
					if bitset != nil {
						found[classID] = bitset
						l1Updates[classID] = bitset
						continue
					}
				}
				stillMissing = append(stillMissing, classID)
			}

			// Populate L1 with L2 data
			if len(l1Updates) > 0 {
				c.l1.SetMulti(l1Updates)
			}

			missing = stillMissing
		}
	}

	return found, missing
}

// SetMulti stores multiple bitsets efficiently
func (c *ScheduleCache) SetMulti(ctx context.Context, bitsets map[int32]*ScheduleBitset) {
	// Set in L1
	c.l1.SetMulti(bitsets)

	// Set in L2 if enabled
	if c.config.EnableL2 && c.l2 != nil {
		items := make(map[string][]byte, len(bitsets))
		for id, bitset := range bitsets {
			items[c.makeKey(id)] = c.serialize(bitset)
		}
		_ = c.l2.MSet(ctx, items, c.config.L2TTL)
	}
}

// Invalidate removes a class from all cache levels
func (c *ScheduleCache) Invalidate(ctx context.Context, classID int32) {
	c.l1.Delete(classID)

	if c.config.EnableL2 && c.l2 != nil {
		_ = c.l2.Delete(ctx, c.makeKey(classID))
	}
}

// makeKey generates Redis key for a class
func (c *ScheduleCache) makeKey(classID int32) string {
	return fmt.Sprintf("schedule:class:%d", classID)
}

// serialize converts a bitset to bytes for Redis storage
func (c *ScheduleCache) serialize(bitset *ScheduleBitset) []byte {
	// Format: [DayPeriodMask[0]|DayPeriodMask[1]|WeeksMask] = 24 bytes
	data := make([]byte, 24)
	binary.LittleEndian.PutUint64(data[0:8], bitset.DayPeriodMask[0])
	binary.LittleEndian.PutUint64(data[8:16], bitset.DayPeriodMask[1])
	binary.LittleEndian.PutUint64(data[16:24], bitset.WeeksMask)
	return data
}

// deserialize converts bytes back to a bitset
func (c *ScheduleCache) deserialize(data []byte, classID int32) *ScheduleBitset {
	if len(data) < 24 {
		return nil
	}
	return &ScheduleBitset{
		DayPeriodMask: [2]uint64{
			binary.LittleEndian.Uint64(data[0:8]),
			binary.LittleEndian.Uint64(data[8:16]),
		},
		WeeksMask: binary.LittleEndian.Uint64(data[16:24]),
		ClassID:   classID,
	}
}

// ============================================================================
// Redis Client Adapter
// ============================================================================

// GoRedisClientAdapter adapts go-redis/v9 Client to RedisClient interface
type GoRedisClientAdapter struct {
	client *redis.Client
}

// NewGoRedisClientAdapter creates a new adapter for go-redis client
func NewGoRedisClientAdapter(client *redis.Client) *GoRedisClientAdapter {
	return &GoRedisClientAdapter{client: client}
}

func (a *GoRedisClientAdapter) Get(ctx context.Context, key string) ([]byte, error) {
	return a.client.Get(ctx, key).Bytes()
}

func (a *GoRedisClientAdapter) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return a.client.Set(ctx, key, value, ttl).Err()
}

func (a *GoRedisClientAdapter) MGet(ctx context.Context, keys []string) ([][]byte, error) {
	results, err := a.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	
	data := make([][]byte, len(results))
	for i, r := range results {
		if r != nil {
			if str, ok := r.(string); ok {
				data[i] = []byte(str)
			}
		}
	}
	return data, nil
}

func (a *GoRedisClientAdapter) MSet(ctx context.Context, items map[string][]byte, ttl time.Duration) error {
	pipe := a.client.Pipeline()
	for k, v := range items {
		pipe.Set(ctx, k, v, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (a *GoRedisClientAdapter) Delete(ctx context.Context, keys ...string) error {
	return a.client.Del(ctx, keys...).Err()
}
