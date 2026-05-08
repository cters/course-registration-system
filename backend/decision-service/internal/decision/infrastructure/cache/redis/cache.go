package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// Redis key patterns as per design document Section 7
const (
	// decision:payload:{decision_name}:{hash_prefix} -> JSON payload (TTL: 7 days)
	PayloadKeyPattern = "decision:payload:%s:%s"

	// decision:current:{decision_name} -> latest hash
	CurrentReferenceKeyPattern = "decision:current:%s"
	// Default TTL for payload cache (7 days as per design doc)
	DefaultPayloadTTL = 7 * 24 * time.Hour
)

// cacheManager implements port.CacheManager using Redis
type cacheManager struct {
	client     *redis.Client
	payloadTTL time.Duration
}

// CacheManagerConfig contains configuration for the cache manager
type CacheManagerConfig struct {
	PayloadTTL time.Duration
}

// DefaultCacheManagerConfig returns the default configuration
func DefaultCacheManagerConfig() CacheManagerConfig {
	return CacheManagerConfig{
		PayloadTTL: DefaultPayloadTTL,
	}
}

// NewCacheManager creates a new Redis cache manager
func NewCacheManager(client *redis.Client, config CacheManagerConfig) port.CacheManager {
	if config.PayloadTTL == 0 {
		config.PayloadTTL = DefaultPayloadTTL
	}

	return &cacheManager{
		client:     client,
		payloadTTL: config.PayloadTTL,
	}
}

// SetPayload stores the decision payload in cache
// Key format: decision:payload:{decision_name}:{hash_prefix}
func (c *cacheManager) SetPayload(decision *decision.DecisionDefinition) error {
	ctx := context.Background()

	// Get hash prefix (first 8 chars)
	hashPrefix := decision.PayloadHash()
	if len(hashPrefix) > 8 {
		hashPrefix = hashPrefix[:8]
	}

	// Build cache key
	key := fmt.Sprintf(PayloadKeyPattern, decision.Name(), hashPrefix)

	// Store payload with TTL
	err := c.client.Set(ctx, key, decision.Payload(), c.payloadTTL).Err()
	if err != nil {
		return fmt.Errorf("failed to set payload cache: %w", err)
	}

	return nil
}

// SetCurrentReference updates the current version reference
// Key format: decision:current:{decision_name} -> latest hash
func (c *cacheManager) SetCurrentReference(decision *decision.DecisionDefinition) error {
	ctx := context.Background()

	// Build reference key
	key := fmt.Sprintf(CurrentReferenceKeyPattern, decision.Name())

	// Store current hash (no TTL - updated on each change)
	err := c.client.Set(ctx, key, decision.PayloadHash(), 0).Err()
	if err != nil {
		return fmt.Errorf("failed to set current reference: %w", err)
	}

	return nil
}

// GetPayload retrieves a decision payload from cache
func (c *cacheManager) GetPayload(decisionName string, hashPrefix string) ([]byte, error) {
	ctx := context.Background()

	// Build cache key
	key := fmt.Sprintf(PayloadKeyPattern, decisionName, hashPrefix)

	// Get payload
	result, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get payload from cache: %w", err)
	}

	return result, nil
}

// GetCurrentHash retrieves the current hash reference for a decision
// Also known as GetCurrentReference for the interface
func (c *cacheManager) GetCurrentHash(decisionName string) (string, error) {
	ctx := context.Background()

	// Build reference key
	key := fmt.Sprintf(CurrentReferenceKeyPattern, decisionName)

	// Get current hash
	result, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil // No reference found
		}
		return "", fmt.Errorf("failed to get current hash: %w", err)
	}

	return result, nil
}

// GetCurrentReference retrieves the current version reference (hash) for a decision
// Implements the CacheManager interface
func (c *cacheManager) GetCurrentReference(decisionName string) (string, error) {
	return c.GetCurrentHash(decisionName)
}

// InvalidateDecision invalidates cache entries for a decision
// Note: We only delete the current reference, not old payloads
// Old payloads will expire naturally via TTL (no SCAN operations as per design doc)
func (c *cacheManager) InvalidateDecision(decisionName string) error {
	ctx := context.Background()

	// Delete current reference only
	// We do NOT use SCAN to find all payload keys (anti-pattern per design doc)
	key := fmt.Sprintf(CurrentReferenceKeyPattern, decisionName)

	err := c.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to invalidate decision cache: %w", err)
	}

	return nil
}

// InvalidateCache is the interface method name for InvalidateDecision
func (c *cacheManager) InvalidateCache(decisionName string) error {
	return c.InvalidateDecision(decisionName)
}

// SetPayloadWithKey stores payload with a specific key (for testing/special cases)
func (c *cacheManager) SetPayloadWithKey(key string, payload []byte, ttl time.Duration) error {
	ctx := context.Background()

	if ttl == 0 {
		ttl = c.payloadTTL
	}

	return c.client.Set(ctx, key, payload, ttl).Err()
}

// GetPayloadByKey retrieves payload by specific key (for testing/special cases)
func (c *cacheManager) GetPayloadByKey(key string) ([]byte, error) {
	ctx := context.Background()

	result, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	return result, nil
}
