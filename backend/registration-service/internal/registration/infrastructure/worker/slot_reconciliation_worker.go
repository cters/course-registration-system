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
//  5. SET Redis key to corrected value (overwrite)
type SlotReconciliationWorker struct {
	redisClient  *redis.Client
	regisRepo    repository.RegistrationRepository
	cacheService service.CacheService
	logger       *zap.Logger
	interval     time.Duration
}

type SlotReconciliationConfig struct {
	Interval time.Duration
}

func DefaultSlotReconciliationConfig() SlotReconciliationConfig {
	return SlotReconciliationConfig{
		Interval: 5 * time.Minute,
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
	correctedCount := 0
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

		// 4. Read current Redis value and compare
		key := fmt.Sprintf(infraCache.ClassRemainingSlotsKeyPrefix, classID)
		currentVal, err := w.redisClient.Get(reconcileCtx, key).Int()
		if err != nil {
			// Key may have expired between scan and now — skip
			continue
		}

		if int32(currentVal) != correctRemaining {
			// 5. Overwrite with correct value (preserve existing TTL)
			ttl, _ := w.redisClient.TTL(reconcileCtx, key).Result()
			if ttl <= 0 {
				ttl = infraCache.SlotTTL
			}
			w.redisClient.Set(reconcileCtx, key, correctRemaining, ttl)

			w.logger.Info("Slot reconciliation: corrected drift",
				zap.Int32("class_id", classID),
				zap.Int("redis_was", currentVal),
				zap.Int32("redis_now", correctRemaining),
				zap.Int32("db_count", dbCount),
				zap.Int32("capacity", capacity),
			)
			correctedCount++
		}
	}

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
