package worker

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	infraCache "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"go.uber.org/zap"
)

const reconciliationBatchSize = 200

// reconcileSlotScript keeps reconciliation semantics equivalent to GET -> compare -> TTL -> SET:
// - Skip if key is missing or not an integer.
// - If value differs from expected, update while preserving TTL.
// - If TTL is missing/non-positive, fall back to SlotTTL.
// Returns [status, current]:
//   status = 1  -> key corrected, current is previous value
//   status = 0  -> already in sync, current is existing value
//   status = -1 -> skipped (missing key or non-integer value)
var reconcileSlotScript = redis.NewScript(`
local key = KEYS[1]
local expected = tonumber(ARGV[1])
local fallback_ttl_ms = tonumber(ARGV[2])

if redis.call("EXISTS", key) == 0 then
	return {-1, 0}
end

local current = tonumber(redis.call("GET", key))
if current == nil then
	return {-1, 0}
end

if current == expected then
	return {0, current}
end

local ttl_ms = redis.call("PTTL", key)
if ttl_ms <= 0 then
	ttl_ms = fallback_ttl_ms
end

redis.call("PSETEX", key, ttl_ms, expected)
return {1, current}
`)

// SlotReconciliationWorker periodically syncs Redis slot counters with the
// ground-truth registration counts in the database.
//
// Why this is needed:
//   - After a DB commit, if the process crashes before ReleaseSlot/ReserveSlot
//     completes, Redis will hold a stale value ("ghost slot").
//   - Over time, the Redis counter can drift from the DB truth.
//
// Approach:
//  1. SCAN Redis for all class:remaining_slots:* keys
//  2. Batch query DB for true registration_count per class
//  3. Fetch capacity per class via CacheService.GetClassFact (cached gRPC)
//  4. Compute correct remaining = capacity - db_count
//  5. Reconcile keys via pipelined script execution (1 round-trip per chunk)
type SlotReconciliationWorker struct {
	redisClient  *redis.Client
	regisRepo    repository.RegistrationRepository
	cacheService service.CacheService
	logger       *zap.Logger
	interval     time.Duration
}

type slotReconcileTarget struct {
	classID          int32
	key              string
	capacity         int32
	dbCount          int32
	correctRemaining int32
}

type SlotReconciliationConfig struct {
	Interval time.Duration
}

func DefaultSlotReconciliationConfig() SlotReconciliationConfig {
	return SlotReconciliationConfig{
		Interval: 1 * time.Minute,
	}
}

func NewSlotReconciliationWorker(
	redisClient *redis.Client,
	regisRepo repository.RegistrationRepository,
	cacheService service.CacheService,
	logger *zap.Logger,
	cfg SlotReconciliationConfig,
) *SlotReconciliationWorker {
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultSlotReconciliationConfig().Interval
	}

	return &SlotReconciliationWorker{
		redisClient:  redisClient,
		regisRepo:    regisRepo,
		cacheService: cacheService,
		logger:       logger.Named("slot-reconciliation"),
		interval:     cfg.Interval,
	}
}

func (w *SlotReconciliationWorker) Start(ctx context.Context) {
	w.logger.Info("Slot reconciliation worker starting",
		zap.Duration("interval", w.interval),
	)

	// Skip initial sync on startup (let the system warm up first)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Slot reconciliation worker stopped")
			return
		case <-ticker.C:
			w.reconcile(ctx)
		}
	}
}

func (w *SlotReconciliationWorker) reconcile(ctx context.Context) {
	reconcileCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// 1. Scan all slot keys in Redis
	classIDs, err := w.scanSlotKeys(reconcileCtx)
	if err != nil {
		w.logger.Error("Slot reconciliation: failed to scan Redis keys", zap.Error(err))
		return
	}

	if len(classIDs) == 0 {
		w.logger.Debug("Slot reconciliation: no slot keys found in Redis")
		return
	}

	// 2. Batch query DB for true registration counts
	dbCounts, err := w.regisRepo.CountByClasses(reconcileCtx, classIDs)
	if err != nil {
		w.logger.Error("Slot reconciliation: failed to query DB counts",
			zap.Int("class_count", len(classIDs)),
			zap.Error(err),
		)
		return
	}

	// 3. For each class, get capacity and compute correct remaining
	targets := make([]slotReconcileTarget, 0, len(classIDs))
	for _, classID := range classIDs {
		dbCount, ok := dbCounts[classID]
		if !ok {
			dbCount = 0 // No registrations in DB
		}

		// Get capacity from cached class fact (this uses Redis cache, so it's fast)
		classFact, err := w.cacheService.GetClassFact(reconcileCtx, classID)
		if err != nil {
			w.logger.Warn("Slot reconciliation: failed to get class fact, skipping",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			continue
		}

		capacity := classFact.TheoryCapacity
		correctRemaining := capacity - dbCount
		if correctRemaining < 0 {
			correctRemaining = 0
		}

		targets = append(targets, slotReconcileTarget{
			classID:          classID,
			key:              fmt.Sprintf(infraCache.ClassRemainingSlotsKeyPrefix, classID),
			capacity:         capacity,
			dbCount:          dbCount,
			correctRemaining: correctRemaining,
		})
	}

	correctedCount := w.reconcileRedisInChunks(reconcileCtx, targets)

	if correctedCount > 0 {
		w.logger.Info("Slot reconciliation completed",
			zap.Int("total_keys", len(classIDs)),
			zap.Int("corrected", correctedCount),
		)
	} else {
		w.logger.Debug("Slot reconciliation: all slots in sync",
			zap.Int("checked", len(classIDs)),
		)
	}
}

func (w *SlotReconciliationWorker) reconcileRedisInChunks(ctx context.Context, targets []slotReconcileTarget) int {
	if len(targets) == 0 {
		return 0
	}

	fallbackTTLms := infraCache.SlotTTL.Milliseconds()
	if fallbackTTLms <= 0 {
		fallbackTTLms = time.Minute.Milliseconds()
	}

	correctedCount := 0
	for start := 0; start < len(targets); start += reconciliationBatchSize {
		end := start + reconciliationBatchSize
		if end > len(targets) {
			end = len(targets)
		}

		chunk := targets[start:end]
		pipe := w.redisClient.Pipeline()
		results := make([]*redis.Cmd, len(chunk))

		for i, target := range chunk {
			results[i] = reconcileSlotScript.Eval(ctx, pipe, []string{target.key}, target.correctRemaining, fallbackTTLms)
		}

		if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
			w.logger.Warn("Slot reconciliation: pipeline exec encountered error",
				zap.Int("batch_size", len(chunk)),
				zap.Error(err),
			)
		}

		for i, cmd := range results {
			target := chunk[i]

			raw, err := cmd.Result()
			if err != nil {
				w.logger.Warn("Slot reconciliation: failed to reconcile key",
					zap.Int32("class_id", target.classID),
					zap.Error(err),
				)
				continue
			}

			resp, ok := raw.([]interface{})
			if !ok || len(resp) != 2 {
				w.logger.Warn("Slot reconciliation: unexpected script response",
					zap.Int32("class_id", target.classID),
				)
				continue
			}

			status, ok := redisNumberToInt64(resp[0])
			if !ok {
				w.logger.Warn("Slot reconciliation: invalid script status",
					zap.Int32("class_id", target.classID),
				)
				continue
			}

			if status != 1 {
				continue
			}

			currentVal, ok := redisNumberToInt64(resp[1])
			if !ok {
				w.logger.Warn("Slot reconciliation: invalid script current value",
					zap.Int32("class_id", target.classID),
				)
				continue
			}

			w.logger.Info("Slot reconciliation: corrected drift",
				zap.Int32("class_id", target.classID),
				zap.Int("redis_was", int(currentVal)),
				zap.Int32("redis_now", target.correctRemaining),
				zap.Int32("db_count", target.dbCount),
				zap.Int32("capacity", target.capacity),
			)
			correctedCount++
		}
	}

	return correctedCount
}

func redisNumberToInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case string:
		parsed, err := strconv.ParseInt(n, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

// scanSlotKeys scans Redis for all class:remaining_slots:* keys and extracts classIDs.
func (w *SlotReconciliationWorker) scanSlotKeys(ctx context.Context) ([]int32, error) {
	pattern := "class:remaining_slots:*"
	var classIDs []int32

	iter := w.redisClient.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		// Extract classID from key "class:remaining_slots:123"
		parts := strings.Split(key, ":")
		if len(parts) != 3 {
			continue
		}
		id, err := strconv.ParseInt(parts[2], 10, 32)
		if err != nil {
			continue
		}
		classIDs = append(classIDs, int32(id))
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("redis SCAN failed: %w", err)
	}

	return classIDs, nil
}
