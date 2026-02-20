package cache

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
)

// CACHE KEY FORMAT:
// schedule:class:{class_id} → serialized ScheduleBitset

type CacheConfig struct {
	TTL time.Duration
}

// DefaultCacheConfig returns sensible defaults for production
func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		TTL: ScheduleBitsetTTL,
	}
}

// ScheduleCache provides two-level caching for schedule bitsets
type ScheduleCache struct {
	redisClient    *redis.Client 
	config CacheConfig
}

// NewScheduleCache creates a new schedule cache
func NewScheduleCache(config CacheConfig, redisClient *redis.Client) *ScheduleCache {
	return &ScheduleCache{
		redisClient:     redisClient,
		config: config,
	}
}

func (c *ScheduleCache) Get(ctx context.Context, classID int32) (*schedule.ScheduleBitset, bool) {
	if c.redisClient == nil {
		return nil, false
	}

	key := c.makeKey(classID)
	data, err := c.redisClient.Get(ctx, key).Bytes()
	if err != nil || len(data) == 0 {
		return nil, false
	}

	bitset := c.deserialize(data, classID)
	if bitset != nil {
		return bitset, true
	}

	return nil, false
}

// Set stores a schedule bitset in cache
func (c *ScheduleCache) Set(ctx context.Context, classID int32, bitset *schedule.ScheduleBitset) {
	if c.redisClient == nil {
		return
	}

	key := c.makeKey(classID)
	data := c.serialize(bitset)
	_ = c.redisClient.Set(ctx, key, data, c.config.TTL).Err()
}

// GetMulti retrieves multiple bitsets efficiently
func (c *ScheduleCache) GetMulti(ctx context.Context, classIDs []int32) (map[int32]*schedule.ScheduleBitset, []int32) {
	found := make(map[int32]*schedule.ScheduleBitset)
	var missing []int32

	if len(classIDs) == 0 {
		return found, missing
	}

	if c.redisClient == nil {
		return found, classIDs // Trả về tất cả là missing nếu không có Redis
	}

	keys := make([]string, len(classIDs))
	for i, id := range classIDs {
		keys[i] = c.makeKey(id)
	}

	// Lấy tất cả từ Redis
	data, err := c.redisClient.MGet(ctx, keys...).Result()
	if err != nil {
		// Nếu Redis lỗi (timeout, rớt mạng), coi như miss toàn bộ để fallback về gRPC
		return found, classIDs 
	}

	for i, d := range data {
		classID := classIDs[i]
		if d != nil {
			if str, ok := d.(string); ok && len(str) > 0 {
				bitset := c.deserialize([]byte(str), classID)
				if bitset != nil {
					found[classID] = bitset
					continue
				}	
			}
		}
		missing = append(missing, classID)
	}

	return found, missing	
}

// SetMulti stores multiple bitsets efficiently
func (c *ScheduleCache) SetMulti(ctx context.Context, bitsets map[int32]*schedule.ScheduleBitset) {
	if c.redisClient == nil || len(bitsets) == 0 {
		return
	}

	items := make(map[string][]byte, len(bitsets))
	for id, bitset := range bitsets {
		items[c.makeKey(id)] = c.serialize(bitset)
	}
	_ = c.redisClient.MSet(ctx, items, c.config.TTL)	
}

func (c *ScheduleCache) Invalidate(ctx context.Context, classID int32) {
	if c.redisClient != nil {
		_ = c.redisClient.Del(ctx, c.makeKey(classID)).Err()
	}	
}

func (c *ScheduleCache) makeKey(classID int32) string {
	return fmt.Sprintf("schedule:class:%d", classID)
}

// serialize converts a bitset to bytes for Redis storage
func (c *ScheduleCache) serialize(bitset *schedule.ScheduleBitset) []byte {
	data := make([]byte, 24)
	binary.LittleEndian.PutUint64(data[0:8], bitset.DayPeriodMask[0])
	binary.LittleEndian.PutUint64(data[8:16], bitset.DayPeriodMask[1])
	binary.LittleEndian.PutUint64(data[16:24], bitset.WeeksMask)
	return data
}

// deserialize converts bytes back to a bitset
func (c *ScheduleCache) deserialize(data []byte, classID int32) *schedule.ScheduleBitset {
	if len(data) < 24 {
		return nil
	}

	bitset := schedule.NewScheduleBitset(classID)
	// Tránh thao tác ghi đè mảng [2]uint64 trực tiếp, truyền thủ công là an toàn nhất
	bitset.DayPeriodMask[0] = binary.LittleEndian.Uint64(data[0:8])
	bitset.DayPeriodMask[1] = binary.LittleEndian.Uint64(data[8:16])
	bitset.WeeksMask = binary.LittleEndian.Uint64(data[16:24])
	
	return bitset
}