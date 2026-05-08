package cache

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

// jsonAPI is a drop-in replacement for encoding/json using jsoniter (2-3x faster).
var jsonAPI = serialization.JSON

const (
	// Cache key prefixes (co-located with the service that uses them)
	classFactKeyPrefix  = "class_fact:"
	periodInfoKeyPrefix = "period_info:"

	registrationPeriodsKey               = "registration_periods"
	registrationPeriodsFilteredKeyPrefix = "reg_periods"

	semesterInfoKeyPrefix = "semester_info:"

	// ClassRemainingSlotsKeyPrefix is the Redis key format for Lua-based slot tracking
	ClassRemainingSlotsKeyPrefix = "class:remaining_slots:%d"
)

type cacheService struct {
	redisClient     *redis.Client
	courseClient    course.CourseServiceClient
	periodRepo      repository.RegistrationPeriodRepository
	semesterRepo    repository.SemesterRepository
	regisRepo       repository.RegistrationRepository // Added for slot reservation fallback
	logger          *zap.Logger
	slotLoadGroup   singleflight.Group // deduplicate cold-cache DB loads per classID
	classFactGroup  singleflight.Group // deduplicate external gRPC calls per classID
	periodInfoGroup singleflight.Group // deduplicate DB loads per periodID
	periodL1        *periodL1Cache     // L1 in-memory cache for period info (capacity 3)
}

// NewCacheService creates a new cache service
func NewCacheService(
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	periodRepo repository.RegistrationPeriodRepository,
	semesterRepo repository.SemesterRepository,
	regisRepo repository.RegistrationRepository, // Added parameter
	logger *zap.Logger,
) service.CacheService {
	return &cacheService{
		redisClient:  redisClient,
		courseClient: courseClient,
		periodRepo:   periodRepo,
		semesterRepo: semesterRepo,
		regisRepo:    regisRepo,
		logger:       logger,
		periodL1:     newPeriodL1Cache(3), // L1: keep 3 most recently accessed periods
	}
}

// Lua script for reserving a slot
// KEYS[1]: class remaining slots key
// ARGV[1]: capacity (not used if key exists, but good for context)
// Returns:
// 1: Success
// 0: Full
// -1: Key missing
var reserveSlotScript = redis.NewScript(`
local key = KEYS[1]
if redis.call("EXISTS", key) == 1 then
	local current = tonumber(redis.call("GET", key))
	if current > 0 then
		redis.call("DECR", key)
		return 1 -- Success
	else
		return 0 -- Full
	end
else
	return -1 -- Missing
end
`)

// ReserveSlot decrements the available slots for a class in Redis.
// Returns service.ErrSlotsFull when no slots remain (callers should map to 409).
// Returns other errors for infrastructure failures (Redis down, DB error).
func (cs *cacheService) ReserveSlot(ctx context.Context, classID int32, capacity int32) error {
	if cs.redisClient == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf(ClassRemainingSlotsKeyPrefix, classID)

	// Try to reserve using Lua script (atomic DECR if slots > 0)
	result, err := reserveSlotScript.Run(ctx, cs.redisClient, []string{key}).Int()
	if err != nil {
		return fmt.Errorf("redis script failed: %w", err)
	}

	if result == 1 {
		return nil // Success — slot reserved
	}

	if result == 0 {
		return service.ErrSlotsFull // Class is full
	}

	// Result == -1: Key missing (cold cache).
	// Use singleflight to dedup concurrent DB loads for the same classID.
	sfKey := fmt.Sprintf("slot_load:%d", classID)
	_, sfErr, _ := cs.slotLoadGroup.Do(sfKey, func() (interface{}, error) {
		currentCount, err := cs.regisRepo.CountByClass(ctx, classID)
		if err != nil {
			return nil, fmt.Errorf("failed to get registration count from db: %w", err)
		}

		remaining := capacity - currentCount
		if remaining < 0 {
			remaining = 0
		}

		// SETNX: only set if not exists (another goroutine may have won the race)
		cs.redisClient.SetNX(ctx, key, remaining, SlotTTL)
		return nil, nil
	})
	if sfErr != nil {
		return sfErr
	}

	// Key is now populated — retry the atomic Lua script
	result, err = reserveSlotScript.Run(ctx, cs.redisClient, []string{key}).Int()
	if err != nil {
		return fmt.Errorf("redis script retry failed: %w", err)
	}

	if result == 1 {
		return nil
	}

	return service.ErrSlotsFull
}

// ReleaseSlot increments the available slots for a class in Redis
func (cs *cacheService) ReleaseSlot(ctx context.Context, classID int32) error {
	if cs.redisClient == nil {
		return nil
	}
	key := fmt.Sprintf(ClassRemainingSlotsKeyPrefix, classID)
	// Simply increment. If key doesn't exist, it's fine (will be reloaded next time)
	// But if we increment a non-existent key, Redis creates it with value 1.
	// We should only increment if it exists.

	script := redis.NewScript(`
		if redis.call("EXISTS", KEYS[1]) == 1 then
			return redis.call("INCR", KEYS[1])
		else
			return 0
		end
	`)

	_, err := script.Run(ctx, cs.redisClient, []string{key}).Result()
	return err
}

// GetClassFact retrieves class fact from cache or fetches from course service
func (cs *cacheService) GetClassFact(ctx context.Context, classID int32) (*course.GetClassFactResponse, error) {
	if cs.redisClient == nil {
		// If redis is not available, fetch directly from course service
		cs.logger.Warn("Redis client not available, fetching from course service directly")
		return cs.courseClient.GetClassFact(ctx, &course.GetClassFactRequest{ClassID: classID})
	}

	cacheKey := fmt.Sprintf("%s%d", classFactKeyPrefix, classID)

	// Try to get from cache
	cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		// Cache hit
		var classFact course.GetClassFactResponse
		if err := jsonAPI.Unmarshal([]byte(cachedData), &classFact); err != nil {
			cs.logger.Warn(
				"Failed to unmarshal cached class fact",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			// Continue to fetch from source on unmarshal error
		} else {
			return &classFact, nil
		}
	} else if err != redis.Nil {
		// Redis error (not miss), log but continue
		cs.logger.Warn(
			"Redis get failed",
			zap.Int32("class_id", classID),
			zap.Error(err),
		)
	}

	// Cache miss or error - fetch from course service
	v, err, _ := cs.classFactGroup.Do(fmt.Sprintf("sf_class_fact:%d", classID), func() (interface{}, error) {
		classFact, err := cs.courseClient.GetClassFact(ctx, &course.GetClassFactRequest{ClassID: classID})
		if err != nil {
			return nil, fmt.Errorf("failed to get class fact from course service: %w", err)
		}

		// Store in cache with TTL
		data, err := jsonAPI.Marshal(classFact)
		if err != nil {
			cs.logger.Warn(
				"Failed to marshal class fact for caching",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			// Return the data even if caching fails
			return classFact, nil
		}

		if err := cs.redisClient.Set(ctx, cacheKey, data, ClassFactTTL).Err(); err != nil {
			// Don't fail the request if caching fails
		}

		return classFact, nil
	})

	if err != nil {
		return nil, err
	}

	return v.(*course.GetClassFactResponse), nil
}

// InvalidateClassFact removes class fact from cache
func (cs *cacheService) InvalidateClassFact(ctx context.Context, classID int32) error {
	if cs.redisClient == nil {
		return nil
	}

	cacheKey := fmt.Sprintf("%s%d", classFactKeyPrefix, classID)
	if err := cs.redisClient.Del(ctx, cacheKey).Err(); err != nil {
		cs.logger.Warn(
			"Failed to invalidate class fact cache",
			zap.Int32("class_id", classID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache: %w", err))
	}

	// cs.logger.Debug(
	// 	"Class fact cache invalidated",
	// 	zap.Int32("class_id", classID),
	// )
	return nil
}

func (cs *cacheService) GetStudentRegistrations(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error) {
	if cs.redisClient == nil {
		return cs.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	}

	cacheKey := BuildStudentRegsKey(studentID, periodID)

	// ── Cache hit ────────────────────────────────────────────────────────
	cachedData, err := cs.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		// Check NOT_FOUND sentinel
		if string(cachedData) == NotFoundSentinel {
			return []*entity.Registration{}, nil
		}

		var regs []*entity.Registration
		if unmarshalErr := jsonAPI.Unmarshal(cachedData, &regs); unmarshalErr == nil {
			return regs, nil
		} else {
			// Unmarshal failed — fall through to DB
			cs.logger.Warn("Failed to unmarshal cached student registrations",
				zap.String("student_id", studentID),
				zap.Int32("period_id", periodID),
				zap.Error(unmarshalErr),
			)
		}
	} else {
		LogCacheError(cs.logger, "GetStudentRegistrations", err)
	}

	// ── Cache miss / error → DB fallback ─────────────────────────────────
	regs, err := cs.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	if err != nil {
		return nil, err
	}

	// ── Async write-back ─────────────────────────────────────────────────
	go func() {
		writeCtx := context.Background()
		var data []byte
		if len(regs) == 0 {
			data = []byte(NotFoundSentinel)
		} else {
			var marshalErr error
			data, marshalErr = jsonAPI.Marshal(regs)
			if marshalErr != nil {
				return
			}
		}
		_ = cs.redisClient.Set(writeCtx, cacheKey, data, StudentRegsTTL).Err()
	}()

	return regs, nil
}

// WriteStudentRegistrations overwrites the student's registration cache directly (write-through).
func (cs *cacheService) WriteStudentRegistrations(ctx context.Context, studentID string, periodID int32, regs []*entity.Registration) error {
	if cs.redisClient == nil {
		return nil
	}
	cacheKey := BuildStudentRegsKey(studentID, periodID)
	var data []byte
	if len(regs) == 0 {
		data = []byte(NotFoundSentinel)
	} else {
		var err error
		data, err = jsonAPI.Marshal(regs)
		if err != nil {
			return err
		}
	}
	return cs.redisClient.Set(ctx, cacheKey, data, StudentRegsTTL).Err()
}

// InvalidateStudentRegistrations removes the cached registrations for a student+period.
func (cs *cacheService) InvalidateStudentRegistrations(ctx context.Context, studentID string, periodID int32) error {
	if cs.redisClient == nil {
		return nil
	}
	cacheKey := BuildStudentRegsKey(studentID, periodID)
	return cs.redisClient.Del(ctx, cacheKey).Err()
}

func (cs *cacheService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if cs.redisClient == nil {
		cs.logger.Warn("Redis client not available, fetching from repository directly")
		return cs.buildRegistrationPeriodDTO(ctx, periodID)
	}

	cacheKey := fmt.Sprintf("registration_period_dto:v1:%d", periodID)

	// ---- Cache hit ----
	cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var dtoRes dto.RegistrationPeriodsRes
		if err := jsonAPI.Unmarshal([]byte(cachedData), &dtoRes); err == nil {
			return &dtoRes, nil
		}

		cs.logger.Warn(
			"Failed to unmarshal cached registration period DTO",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
	} else if err != redis.Nil {
		cs.logger.Warn(
			"Redis get failed",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
	}

	// ---- Cache miss ----
	dtoRes, err := cs.buildRegistrationPeriodDTO(ctx, periodID)
	if err != nil {
		return nil, err
	}

	data, err := jsonAPI.Marshal(dtoRes)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal registration period DTO for caching",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
		return dtoRes, nil
	}

	if err := cs.redisClient.Set(
		ctx,
		cacheKey,
		data,
		PeriodDTOTTL,
	).Err(); err != nil {
		cs.logger.Warn(
			"Failed to cache registration period DTO",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
	}

	return dtoRes, nil
}

// GetPeriodInfo retrieves period info using a two-level cache:
//
//	L1 – in-memory LRU (capacity 3, zero-latency)
//	L2 – Redis (distributed, TTL-based)
//	L3 – PostgreSQL (source of truth)
func (cs *cacheService) GetPeriodInfo(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error) {
	// ── L1: in-memory lookup (fastest) ──────────────────────────────────
	if p, ok := cs.periodL1.Get(periodID); ok {
		return p, nil
	}

	// ── L2: Redis lookup ────────────────────────────────────────────────
	if cs.redisClient != nil {
		cacheKey := fmt.Sprintf("%s%d", periodInfoKeyPrefix, periodID)

		cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var periodInfo entity.RegistrationPeriods
			if err := jsonAPI.Unmarshal([]byte(cachedData), &periodInfo); err != nil {
				cs.logger.Warn(
					"Failed to unmarshal cached period info",
					zap.Int32("period_id", periodID),
					zap.Error(err),
				)
				// Continue to fetch from source on unmarshal error
			} else {
				// Promote to L1
				cs.periodL1.Put(periodID, &periodInfo)
				return &periodInfo, nil
			}
		} else if err != redis.Nil {
			cs.logger.Warn(
				"Redis get failed",
				zap.Int32("period_id", periodID),
				zap.Error(err),
			)
		}
	} else {
		cs.logger.Warn("Redis client not available, falling back to repository")
	}

	// ── L3: DB fallback ─────────────────────────────────────────────────
	v, err, _ := cs.periodInfoGroup.Do(fmt.Sprintf("sf_period_info:%d", periodID), func() (interface{}, error) {
		periodInfo, err := cs.periodRepo.GetRegistrationPeriodById(ctx, periodID)
		if err != nil {
			return nil, fmt.Errorf("failed to get period info from repository: %w", err)
		}

		// Populate L1
		cs.periodL1.Put(periodID, periodInfo)

		// Populate L2 (Redis)
		if cs.redisClient != nil {
			data, err := jsonAPI.Marshal(periodInfo)
			if err != nil {
				cs.logger.Warn(
					"Failed to marshal period info for caching",
					zap.Int32("period_id", periodID),
					zap.Error(err),
				)
			} else {
				cacheKey := fmt.Sprintf("%s%d", periodInfoKeyPrefix, periodID)
				if err := cs.redisClient.Set(ctx, cacheKey, data, PeriodInfoTTL).Err(); err != nil {
					cs.logger.Warn(
						"Failed to cache period info",
						zap.Int32("period_id", periodID),
						zap.Error(err),
					)
				}
			}
		}

		return periodInfo, nil
	})

	if err != nil {
		return nil, err
	}

	return v.(*entity.RegistrationPeriods), nil
}

// InvalidatePeriodInfo removes period info from both L1 (memory) and L2 (Redis) caches.
func (cs *cacheService) InvalidatePeriodInfo(ctx context.Context, periodID int32) error {
	// Always invalidate L1 regardless of Redis availability
	cs.periodL1.Invalidate(periodID)

	if cs.redisClient == nil {
		return nil
	}

	cacheKey := fmt.Sprintf("%s%d", periodInfoKeyPrefix, periodID)
	if err := cs.redisClient.Del(ctx, cacheKey).Err(); err != nil {
		cs.logger.Warn(
			"Failed to invalidate period info cache",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache: %w", err))
	}
	return nil
}

// GetSemesterInfo retrieves semester info from cache or fetches from repository
func (cs *cacheService) GetSemesterInfo(ctx context.Context, semesterID int32) (*entity.Semester, error) {
	if cs.redisClient == nil {
		// If redis is not available, fetch directly from repository
		cs.logger.Warn("Redis client not available, fetching from repository directly")
		return cs.semesterRepo.GetSemesterById(ctx, semesterID)
	}

	cacheKey := fmt.Sprintf("%s%d", semesterInfoKeyPrefix, semesterID)

	// Try to get from cache
	cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		// Cache hit
		var semester entity.Semester
		if err := jsonAPI.Unmarshal([]byte(cachedData), &semester); err != nil {
			cs.logger.Warn(
				"Failed to unmarshal cached semester info",
				zap.Int32("semester_id", semesterID),
				zap.Error(err),
			)
			// Continue to fetch from source on unmarshal error
		} else {
			// cs.logger.Debug(
			// 	"Semester info cache hit",
			// 	zap.Int32("semester_id", semesterID),
			// )
			return &semester, nil
		}
	} else if err != redis.Nil {
		// Redis error (not miss), log but continue
		cs.logger.Warn(
			"Redis get failed",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
	}

	// Cache miss or error - fetch from repository
	semester, err := cs.semesterRepo.GetSemesterById(ctx, semesterID)
	if err != nil {
		return nil, fmt.Errorf("failed to get semester from repository: %w", err)
	}

	// Store in cache with TTL
	data, err := jsonAPI.Marshal(semester)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal semester info for caching",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		// Return the data even if caching fails
		return semester, nil
	}

	if err := cs.redisClient.Set(ctx, cacheKey, data, SemesterInfoTTL).Err(); err != nil {
		cs.logger.Warn(
			"Failed to cache semester info",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		// Don't fail the request if caching fails
	} else {
		// cs.logger.Debug(
		// 	"Semester info cached successfully",
		// 	zap.Int32("semester_id", semesterID),
		// 	zap.Duration("ttl", SemesterInfoTTL),
		// )
	}

	return semester, nil
}

// InvalidateSemesterInfo removes semester info from cache
func (cs *cacheService) InvalidateSemesterInfo(ctx context.Context, semesterID int32) error {
	if cs.redisClient == nil {
		return nil
	}

	cacheKey := fmt.Sprintf("%s%d", semesterInfoKeyPrefix, semesterID)
	if err := cs.redisClient.Del(ctx, cacheKey).Err(); err != nil {
		cs.logger.Warn(
			"Failed to invalidate semester info cache",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache: %w", err))
	}

	// cs.logger.Debug(
	// 	"Semester info cache invalidated",
	// 	zap.Int32("semester_id", semesterID),
	// )
	return nil
}

func (cs *cacheService) GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*dto.RegistrationPeriodsRes, error) {
	if isActive != nil {
		periods, err := cs.periodRepo.GetRegistrationPeriods(ctx, isActive)
		if err != nil {
			return nil, fmt.Errorf("failed to get filtered registration periods from repository: %w", err)
		}
		// Convert entities to DTOs
		dtos := make([]*dto.RegistrationPeriodsRes, len(periods))
		for i, p := range periods {
			dtos[i] = &dto.RegistrationPeriodsRes{
				PeriodID:          p.PeriodID,
				SemesterID:        p.SemesterID,
				SemesterCode:      p.SemesterCode,
				SemesterName:      p.SemesterName,
				PeriodName:        p.PeriodName,
				PeriodDescription: p.PeriodDescription,
				StartDate:         p.StartDate,
				EndDate:           p.EndDate,
				IsActive:          p.IsActive,
			}
		}
		return dtos, nil
	}

	// For unfiltered queries, use cache
	if cs.redisClient == nil {
		cs.logger.Warn("Redis client not available, fetching from repository directly")
		periods, err := cs.periodRepo.GetRegistrationPeriods(ctx, nil)
		if err != nil {
			return nil, err
		}
		// Convert entities to DTOs
		dtos := make([]*dto.RegistrationPeriodsRes, len(periods))
		for i, p := range periods {
			dtos[i] = &dto.RegistrationPeriodsRes{
				PeriodID:          p.PeriodID,
				SemesterID:        p.SemesterID,
				SemesterCode:      p.SemesterCode,
				SemesterName:      p.SemesterName,
				PeriodName:        p.PeriodName,
				PeriodDescription: p.PeriodDescription,
				StartDate:         p.StartDate,
				EndDate:           p.EndDate,
				IsActive:          p.IsActive,
			}
		}
		return dtos, nil
	}

	// Try to get DTOs from cache
	cachedData, err := cs.redisClient.Get(ctx, registrationPeriodsKey).Result()
	if err == nil {
		// Cache hit - unmarshal cached DTOs directly (no conversion needed)
		var periodDTOs []*dto.RegistrationPeriodsRes
		if err := jsonAPI.Unmarshal([]byte(cachedData), &periodDTOs); err != nil {
			cs.logger.Warn(
				"Failed to unmarshal cached registration periods",
				zap.Error(err),
			)
			// Continue to fetch from source on unmarshal error
		} else {
			return periodDTOs, nil
		}
	} else if err != redis.Nil {
		// Redis error (not miss), log but continue
		cs.logger.Warn(
			"Redis get failed",
			zap.Error(err),
		)
	}

	// Cache miss or error - fetch entities from repository
	periods, err := cs.periodRepo.GetRegistrationPeriods(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration periods from repository: %w", err)
	}

	// Convert entities to DTOs once
	periodDTOs := make([]*dto.RegistrationPeriodsRes, len(periods))
	for i, p := range periods {
		periodDTOs[i] = &dto.RegistrationPeriodsRes{
			PeriodID:          p.PeriodID,
			SemesterID:        p.SemesterID,
			SemesterCode:      p.SemesterCode,
			SemesterName:      p.SemesterName,
			PeriodName:        p.PeriodName,
			PeriodDescription: p.PeriodDescription,
			StartDate:         p.StartDate,
			EndDate:           p.EndDate,
			IsActive:          p.IsActive,
		}
	}

	// Cache the converted DTOs
	data, err := jsonAPI.Marshal(periodDTOs)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal registration periods DTOs for caching",
			zap.Error(err),
		)
		return periodDTOs, nil
	}

	if err := cs.redisClient.Set(ctx, registrationPeriodsKey, data, PeriodListTTL).Err(); err != nil {
		cs.logger.Warn(
			"Failed to cache registration periods",
			zap.Error(err),
		)
	}

	return periodDTOs, nil
}

// buildRegistrationPeriodsFilteredKey creates cache key: reg_periods:sem_{id}:act_{bool}:p_{page}:l_{limit}
func buildRegistrationPeriodsFilteredKey(semesterID *int32, isActive *bool, page, limit int32) string {
	semesterPart := "all"
	if semesterID != nil {
		semesterPart = fmt.Sprintf("sem_%d", *semesterID)
	}

	activePart := "any"
	if isActive != nil {
		if *isActive {
			activePart = "act_true"
		} else {
			activePart = "act_false"
		}
	}

	return fmt.Sprintf("%s:%s:%s:p_%d:l_%d", registrationPeriodsFilteredKeyPrefix, semesterPart, activePart, page, limit)
}

// GetRegistrationPeriodsFiltered retrieves cached paginated registration periods with filters
// Cache key format: reg_periods:sem_{id}:act_{bool}:p_{page}:l_{limit}
// TTL: 1 hour (invalidation handled by semester-based pattern deletion)
func (cs *cacheService) GetRegistrationPeriodsFiltered(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error) {
	if filter == nil {
		return nil, response.NewValidationError("filter is required")
	}

	// Set defaults
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	cacheKey := buildRegistrationPeriodsFilteredKey(filter.SemesterID, filter.IsActive, filter.Page, filter.Limit)

	// Try to get from cache if Redis is available
	if cs.redisClient != nil {
		cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			// Cache hit - unmarshal and return
			var result dto.PaginatedRegistrationPeriodsRes
			if err := jsonAPI.Unmarshal([]byte(cachedData), &result); err != nil {
				cs.logger.Warn(
					"Failed to unmarshal cached registration periods filtered",
					zap.String("key", cacheKey),
					zap.Error(err),
				)
				// Continue to fetch from DB on unmarshal error
			} else {
				return &result, nil
			}
		} else if err != redis.Nil {
			// Redis error (not miss), log but continue
			cs.logger.Warn(
				"Redis get failed",
				zap.String("key", cacheKey),
				zap.Error(err),
			)
		}
	}

	// Cache miss or Redis unavailable - fetch from repository
	offset := int64((filter.Page - 1) * filter.Limit)

	periods, total, err := cs.periodRepo.GetRegistrationPeriodsWithFilter(
		ctx,
		filter.SemesterID,
		filter.IsActive,
		offset,
		filter.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get filtered registration periods from repository: %w", err)
	}

	// Convert entities to DTOs
	dtos := make([]*dto.RegistrationPeriodsRes, len(periods))
	for i, p := range periods {
		dtos[i] = &dto.RegistrationPeriodsRes{
			PeriodID:          p.PeriodID,
			SemesterID:        p.SemesterID,
			SemesterCode:      p.SemesterCode,
			SemesterName:      p.SemesterName,
			PeriodName:        p.PeriodName,
			PeriodDescription: p.PeriodDescription,
			StartDate:         p.StartDate,
			EndDate:           p.EndDate,
			IsActive:          p.IsActive,
		}
	}

	// Calculate total pages
	totalPages := (total + int64(filter.Limit) - 1) / int64(filter.Limit)
	if totalPages == 0 {
		totalPages = 1
	}

	result := &dto.PaginatedRegistrationPeriodsRes{
		Data:       dtos,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	}

	// Cache the result if Redis is available
	if cs.redisClient != nil {
		data, err := jsonAPI.Marshal(result)
		if err != nil {
			cs.logger.Warn(
				"Failed to marshal registration periods filtered for caching",
				zap.Error(err),
			)
			return result, nil
		}

		if err := cs.redisClient.Set(ctx, cacheKey, data, PeriodFilteredTTL).Err(); err != nil {
			cs.logger.Warn(
				"Failed to cache registration periods filtered",
				zap.String("key", cacheKey),
				zap.Error(err),
			)
		}
	}

	return result, nil
}

// InvalidateRegistrationPeriods removes registration periods list from cache
func (cs *cacheService) InvalidateRegistrationPeriods(ctx context.Context) error {
	if cs.redisClient == nil {
		return nil
	}

	if err := cs.redisClient.Del(ctx, registrationPeriodsKey).Err(); err != nil {
		cs.logger.Warn(
			"Failed to invalidate registration periods cache",
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache: %w", err))
	}

	return nil
}

// InvalidateRegistrationPeriodsBySemester invalidates all cached pages for a specific semester
// Pattern: reg_periods:sem_{semesterID}:*
// Called when a period is created, updated, or deleted for that semester
func (cs *cacheService) InvalidateRegistrationPeriodsBySemester(ctx context.Context, semesterID int32) error {
	if cs.redisClient == nil {
		return nil
	}

	const unlinkBatchSize = 1000

	// Build pattern: reg_periods:sem_{id}:*
	pattern := fmt.Sprintf("%s:sem_%d:*", registrationPeriodsFilteredKeyPrefix, semesterID)

	// Use SCAN to find matching keys and unlink them in batches
	iter := cs.redisClient.Scan(ctx, 0, pattern, 0).Iterator()
	var deletedCount int64
	var unlinkErrors int
	var firstUnlinkErr error
	keysBatch := make([]string, 0, unlinkBatchSize)

	flushBatch := func() {
		if len(keysBatch) == 0 {
			return
		}

		removed, err := cs.redisClient.Unlink(ctx, keysBatch...).Result()
		if err != nil {
			unlinkErrors++
			if firstUnlinkErr == nil {
				firstUnlinkErr = err
			}
			cs.logger.Warn(
				"Failed to unlink cache key batch",
				zap.Int32("semester_id", semesterID),
				zap.Int("batch_size", len(keysBatch)),
				zap.Error(err),
			)
		} else {
			deletedCount += removed
		}

		keysBatch = keysBatch[:0]
	}

	for iter.Next(ctx) {
		keysBatch = append(keysBatch, iter.Val())
		if len(keysBatch) >= unlinkBatchSize {
			flushBatch()
		}
	}

	// Flush remaining keys (including odd/final remainder smaller than batch size).
	flushBatch()

	if err := iter.Err(); err != nil {
		cs.logger.Warn(
			"Failed to scan cache keys",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache pattern: %w", err))
	}

	if unlinkErrors > 0 {
		return response.NewInternalServerError(fmt.Errorf("failed to unlink one or more cache key batches: %w", firstUnlinkErr))
	}

	if deletedCount > 0 {
		cs.logger.Info(
			"Invalidated registration periods cache",
			zap.Int32("semester_id", semesterID),
			zap.Int64("unlinked_keys", deletedCount),
		)
	}

	return nil
}

func (cs *cacheService) buildRegistrationPeriodDTO(
	ctx context.Context,
	periodID int32,
) (*dto.RegistrationPeriodsRes, error) {

	period, err := cs.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("period not found")
		}
		return nil, response.NewInternalServerError(
			fmt.Errorf("get period info: %w", err),
		)
	}

	semester, err := cs.semesterRepo.GetSemesterById(ctx, period.SemesterID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError("semester not found")
		}
		return nil, response.NewInternalServerError(
			fmt.Errorf("get semester info: %w", err),
		)
	}

	return &dto.RegistrationPeriodsRes{
		PeriodID:          period.PeriodID,
		SemesterID:        period.SemesterID,
		SemesterCode:      semester.SemesterCode,
		SemesterName:      semester.SemesterName,
		PeriodName:        period.PeriodName,
		PeriodDescription: period.PeriodDescription,
		StartDate:         period.StartDate,
		EndDate:           period.EndDate,
		IsActive:          period.IsActive,
	}, nil
}

// ════════════════════════════════════════════════════════════════════════════════
// Enrolled Set (Layer 1 Gatekeeper) — Redis Set of class_ids per student+period
// ════════════════════════════════════════════════════════════════════════════════

// IsEnrolled checks if the student is already enrolled in a class for the given period.
// Uses SISMEMBER — O(1) for intset (binary search for small sets, hash for large).
func (cs *cacheService) IsEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) (bool, error) {
	key := BuildEnrolledSetKey(studentID, periodID)
	return cs.redisClient.SIsMember(ctx, key, classID).Result()
}

// AddEnrolled adds a class_id to the student's enrolled set and refreshes TTL.
// Called after successful enrollment (Phase C post-commit).
func (cs *cacheService) AddEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) error {
	key := BuildEnrolledSetKey(studentID, periodID)
	pipe := cs.redisClient.Pipeline()
	pipe.SAdd(ctx, key, classID)
	pipe.Expire(ctx, key, EnrolledSetTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// RemoveEnrolled removes a class_id from the student's enrolled set.
// Called after successful withdrawal or class change.
func (cs *cacheService) RemoveEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) error {
	key := BuildEnrolledSetKey(studentID, periodID)
	return cs.redisClient.SRem(ctx, key, classID).Err()
}

// WarmEnrolledSet loads all enrolled class_ids from DB into a Redis Set.
// Uses Redis Pipeline: DEL + SADD(batch) + EXPIRE in a single round-trip.
func (cs *cacheService) WarmEnrolledSet(ctx context.Context, studentID string, periodID int32) error {
	regs, err := cs.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	if err != nil {
		return fmt.Errorf("warm enrolled set: query DB: %w", err)
	}

	key := BuildEnrolledSetKey(studentID, periodID)

	// Collect only "approved" class IDs
	classIDs := make([]interface{}, 0, len(regs))
	for _, r := range regs {
		if r.RegistrationStatus == "approved" {
			classIDs = append(classIDs, r.ClassID)
		}
	}

	pipe := cs.redisClient.Pipeline()
	pipe.Del(ctx, key) // wipe stale data
	if len(classIDs) > 0 {
		pipe.SAdd(ctx, key, classIDs...)
	}
	pipe.Expire(ctx, key, EnrolledSetTTL)
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("warm enrolled set: redis pipeline: %w", err)
	}
	return nil
}
func (cs *cacheService) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.CacheableStudentEnrollmentFacts, error) {
	if cs.redisClient == nil {
		return nil, nil
	}

	// Support both legacy key and auth-service warmup key.
	cacheKeys := []string{
		fmt.Sprintf("student:facts:%s", studentID),
		fmt.Sprintf("auth:student:facts:%s", studentID),
	}

	cachedValues, err := cs.redisClient.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		for _, cacheKey := range cacheKeys {
			cs.logger.Warn("GetStudentEnrollmentFacts redis get failed",
				zap.String("student_id", studentID),
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		}
		return nil, nil
	}

	for i, cacheKey := range cacheKeys {
		if i >= len(cachedValues) || cachedValues[i] == nil {
			continue
		}

		var raw string
		switch v := cachedValues[i].(type) {
		case string:
			raw = v
		case []byte:
			raw = string(v)
		default:
			cs.logger.Warn("GetStudentEnrollmentFacts unmarshal failed",
				zap.String("student_id", studentID),
				zap.String("cache_key", cacheKey),
				zap.Error(fmt.Errorf("unexpected Redis value type %T", cachedValues[i])),
			)
			continue
		}

		var fact entity.CacheableStudentEnrollmentFacts
		if err := jsonAPI.Unmarshal([]byte(raw), &fact); err != nil {
			cs.logger.Warn("GetStudentEnrollmentFacts unmarshal failed",
				zap.String("student_id", studentID),
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
			continue
		}

		return &fact, nil
	}

	return nil, nil
}

func (cs *cacheService) GetSubjectRuleFact(ctx context.Context, subjectID string) (*entity.CacheableSubjectPrereqMask, error) {
	facts, err := cs.BatchGetSubjectRuleFacts(ctx, []string{subjectID})
	if fact := facts[subjectID]; fact != nil {
		return fact, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, nil
}

func (cs *cacheService) BatchGetSubjectRuleFacts(ctx context.Context, subjectIDs []string) (map[string]*entity.CacheableSubjectPrereqMask, error) {
	factsBySubject := make(map[string]*entity.CacheableSubjectPrereqMask, len(subjectIDs))
	if len(subjectIDs) == 0 {
		return factsBySubject, nil
	}

	uniqueSubjectIDs := make([]string, 0, len(subjectIDs))
	seen := make(map[string]struct{}, len(subjectIDs))
	for _, rawID := range subjectIDs {
		subjectID := strings.TrimSpace(rawID)
		if subjectID == "" {
			continue
		}
		if _, ok := seen[subjectID]; ok {
			continue
		}
		seen[subjectID] = struct{}{}
		uniqueSubjectIDs = append(uniqueSubjectIDs, subjectID)
	}
	if len(uniqueSubjectIDs) == 0 {
		return factsBySubject, nil
	}

	misses := make([]string, 0, len(uniqueSubjectIDs))

	if cs.redisClient != nil {
		cacheKeys := make([]string, 0, len(uniqueSubjectIDs))
		for _, subjectID := range uniqueSubjectIDs {
			cacheKeys = append(cacheKeys, fmt.Sprintf("subject:prereq:%s", subjectID))
		}

		cachedValues, err := cs.redisClient.MGet(ctx, cacheKeys...).Result()
		if err != nil {
			cs.logger.Warn("BatchGetSubjectRuleFacts redis MGET failed, fallback to gRPC",
				zap.Int("subject_count", len(uniqueSubjectIDs)),
				zap.Error(err),
			)
			misses = append(misses, uniqueSubjectIDs...)
		} else {
			for i, subjectID := range uniqueSubjectIDs {
				if i >= len(cachedValues) || cachedValues[i] == nil {
					misses = append(misses, subjectID)
					continue
				}

				raw, ok := cachedValues[i].(string)
				if !ok {
					if b, isBytes := cachedValues[i].([]byte); isBytes {
						raw = string(b)
					} else {
						cs.logger.Warn("BatchGetSubjectRuleFacts unexpected Redis value type",
							zap.String("subject_id", subjectID),
						)
						misses = append(misses, subjectID)
						continue
					}
				}

				var fact entity.CacheableSubjectPrereqMask
				if unmarshalErr := jsonAPI.Unmarshal([]byte(raw), &fact); unmarshalErr != nil {
					cs.logger.Warn("BatchGetSubjectRuleFacts unmarshal failed, fallback to gRPC",
						zap.String("subject_id", subjectID),
						zap.Error(unmarshalErr),
					)
					misses = append(misses, subjectID)
					continue
				}

				factsBySubject[subjectID] = &fact
			}
		}
	} else {
		misses = append(misses, uniqueSubjectIDs...)
	}

	if len(misses) == 0 {
		return factsBySubject, nil
	}

	fetchedForWriteBack := make(map[string]*entity.CacheableSubjectPrereqMask, len(misses))
	failureCount := 0

	for _, subjectID := range misses {
		resp, err := cs.courseClient.GetSubjectPrerequisiteMask(ctx, &course.GetSubjectPrerequisiteMaskRequest{
			SubjectId: subjectID,
		})
		if err != nil {
			failureCount++
			cs.logger.Warn("BatchGetSubjectRuleFacts gRPC fetch failed",
				zap.String("subject_id", subjectID),
				zap.Error(err),
			)
			continue
		}

		fact := &entity.CacheableSubjectPrereqMask{
			SubjectID:       resp.SubjectId,
			BitmaskIndex:    int16(resp.SubjectBitmaskIndex),
			RequiredMask:    resp.RequiredMask,
			ParallelMask:    resp.ParallelMask,
			RecommendedMask: resp.RecommendedMask,
		}

		factsBySubject[subjectID] = fact
		fetchedForWriteBack[subjectID] = fact
	}

	if cs.redisClient != nil && len(fetchedForWriteBack) > 0 {
		pipe := cs.redisClient.Pipeline()
		queuedWrite := 0
		for subjectID, fact := range fetchedForWriteBack {
			data, marshalErr := jsonAPI.Marshal(fact)
			if marshalErr != nil {
				cs.logger.Warn("BatchGetSubjectRuleFacts marshal failed, skip cache write-back",
					zap.String("subject_id", subjectID),
					zap.Error(marshalErr),
				)
				continue
			}
			pipe.Set(ctx, fmt.Sprintf("subject:prereq:%s", subjectID), data, 24*time.Hour)
			queuedWrite++
		}

		if queuedWrite > 0 {
			if _, err := pipe.Exec(ctx); err != nil {
				cs.logger.Warn("BatchGetSubjectRuleFacts pipeline write-back failed",
					zap.Int("subject_count", queuedWrite),
					zap.Error(err),
				)
			}
		}
	}

	if failureCount > 0 {
		return factsBySubject, fmt.Errorf("batch get subject rule facts: failed %d/%d misses", failureCount, len(misses))
	}

	return factsBySubject, nil
}

func (cs *cacheService) GetStudentPassedMask(ctx context.Context, studentID string) (*entity.CacheableStudentPassedMask, error) {
	cacheKey := fmt.Sprintf("student:passed:%s", studentID)

	// Try Redis first
	if cs.redisClient != nil {
		cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var fact entity.CacheableStudentPassedMask
			if err := jsonAPI.Unmarshal([]byte(cachedData), &fact); err == nil {
				return &fact, nil
			}
			cs.logger.Warn("GetStudentPassedMask unmarshal failed, fallback to gRPC",
				zap.String("student_id", studentID),
			)
		} else if err != redis.Nil {
			cs.logger.Warn("GetStudentPassedMask redis get failed, fallback to gRPC",
				zap.String("student_id", studentID),
				zap.Error(err),
			)
		}
	}

	// Cache miss -> fallback to Course gRPC
	resp, err := cs.courseClient.GetStudentPassedSubjectsMask(ctx, &course.GetStudentPassedSubjectsMaskRequest{
		StudentId: studentID,
	})
	if err != nil {
		return nil, fmt.Errorf("get student passed mask from course service: %w", err)
	}

	fact := &entity.CacheableStudentPassedMask{
		StudentID:          studentID,
		PassedSubjectsMask: resp.PassedSubjectsMask,
		PassedSubjectIDs:   resp.PassedSubjectIds,
		TotalCreditsEarned: resp.TotalCreditsEarned,
	}

	// Best-effort write-back
	if cs.redisClient != nil {
		go func(f *entity.CacheableStudentPassedMask) {
			data, marshalErr := jsonAPI.Marshal(f)
			if marshalErr != nil {
				return
			}
			_ = cs.redisClient.Set(context.Background(), cacheKey, data, 5*time.Minute).Err()
		}(fact)
	}

	return fact, nil
}
