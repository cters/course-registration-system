package cache

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

const (
	// ClassFactCacheTTL: 1 hour for class fact (changes rarely)
	ClassFactCacheTTL = 1 * time.Hour
	classFactKeyPrefix = "class_fact:"

	// PeriodInfoCacheTTL: 24 hours for period info (changes once per period)
	PeriodInfoCacheTTL = 24 * time.Hour
	RegistrationPeriodCacheTTL = 24 * time.Hour
	periodInfoKeyPrefix = "period_info:"

	// RegistrationPeriodsCacheTTL: 24 hours for registration periods list (changes rarely)
	RegistrationPeriodsCacheTTL = 24 * time.Hour
	registrationPeriodsKey      = "registration_periods"

	// RegistrationPeriodsFilteredCacheTTL: 1 hour for filtered/paginated results
	RegistrationPeriodsFilteredCacheTTL = 1 * time.Hour
	registrationPeriodsFilteredKeyPrefix = "reg_periods"

	// SemesterInfoCacheTTL: 24 hours for semester info (static data, rarely changes)
	SemesterInfoCacheTTL = 24 * time.Hour
	semesterInfoKeyPrefix = "semester_info:"

	// ClassRemainingSlotsKeyPrefix: Key for remaining slots
	ClassRemainingSlotsKeyPrefix = "class:remaining_slots:%d"
)

type cacheService struct {
	redisClient  *redis.Client
	courseClient course.CourseServiceClient
	periodRepo   repository.RegistrationPeriodRepository
	semesterRepo repository.SemesterRepository
	regisRepo    repository.RegistrationRepository // Added for slot reservation fallback
	logger       *zap.Logger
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

// ReserveSlot decrements the available slots for a class in Redis
func (cs *cacheService) ReserveSlot(ctx context.Context, classID int32, capacity int32) error {
	if cs.redisClient == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf(ClassRemainingSlotsKeyPrefix, classID)

	// Try to reserve using Lua script
	result, err := reserveSlotScript.Run(ctx, cs.redisClient, []string{key}).Int()
	if err != nil {
		return fmt.Errorf("redis script failed: %w", err)
	}

	if result == 1 {
		return nil // Success
	}

	if result == 0 {
		return fmt.Errorf("class is full")
	}

	// Result == -1: Key missing, need to load from DB
	// Use a lock or just optimistic concurrency?
	// Since we are in a high concurrency scenario, we should try to load it.
	// To avoid thundering herd, we could use a distributed lock, but for now let's try simple SETNX.
	
	// 1. Get current registration count from DB
	currentCount, err := cs.regisRepo.GetRegistrationCount(ctx, classID)
	if err != nil {
		return fmt.Errorf("failed to get registration count from db: %w", err)
	}

	remaining := capacity - currentCount
	if remaining < 0 {
		remaining = 0
	}

	// 2. Set NX (only if not exists)
	// We use SETNX to avoid overwriting if someone else just set it
	_, err = cs.redisClient.SetNX(ctx, key, remaining, 24*time.Hour).Result()
	if err != nil {
		return fmt.Errorf("redis setnx failed: %w", err)
	}

	// If we successfully set it, or if someone else set it, we retry the reservation
	// If we set it, we still need to decrement it for OUR request.
	// But wait, if we set it to `remaining`, does that include our current request? No.
	// So we need to decrement after setting.
	
	// Retry the script
	result, err = reserveSlotScript.Run(ctx, cs.redisClient, []string{key}).Int()
	if err != nil {
		return fmt.Errorf("redis script retry failed: %w", err)
	}

	if result == 1 {
		return nil
	}
	
	return fmt.Errorf("class is full")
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
		if err := json.Unmarshal([]byte(cachedData), &classFact); err != nil {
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
	classFact, err := cs.courseClient.GetClassFact(ctx, &course.GetClassFactRequest{ClassID: classID})
	if err != nil {
		return nil, fmt.Errorf("failed to get class fact from course service: %w", err)
	}

	// Store in cache with TTL
	data, err := json.Marshal(classFact)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal class fact for caching",
			zap.Int32("class_id", classID),
			zap.Error(err),
		)
		// Return the data even if caching fails
		return classFact, nil
	}

	if err := cs.redisClient.Set(ctx, cacheKey, data, ClassFactCacheTTL).Err(); err != nil {
		// cs.logger.Warn(
		// 	"Failed to cache class fact",
		// 	zap.Int32("class_id", classID),
		// 	zap.Error(err),
		// )
		// Don't fail the request if caching fails
	} else {
		// cs.logger.Debug(
		// 	"Class fact cached successfully",
		// 	zap.Int32("class_id", classID),
		// 	zap.Duration("ttl", ClassFactCacheTTL),
		// )
	}

	return classFact, nil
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
		if err := json.Unmarshal([]byte(cachedData), &dtoRes); err == nil {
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

	data, err := json.Marshal(dtoRes)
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
		RegistrationPeriodCacheTTL,
	).Err(); err != nil {
		cs.logger.Warn(
			"Failed to cache registration period DTO",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
	}

	return dtoRes, nil
}

// GetPeriodInfo retrieves period info from cache or fetches from repository
func (cs *cacheService) GetPeriodInfo(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error) {
	if cs.redisClient == nil {
		// If redis is not available, fetch directly from repository
		cs.logger.Warn("Redis client not available, fetching from repository directly")
		return cs.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	}

	cacheKey := fmt.Sprintf("%s%d", periodInfoKeyPrefix, periodID)

	// Try to get from cache
	cachedData, err := cs.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		// Cache hit
		var periodInfo entity.RegistrationPeriods
		if err := json.Unmarshal([]byte(cachedData), &periodInfo); err != nil {
			cs.logger.Warn(
				"Failed to unmarshal cached period info",
				zap.Int32("period_id", periodID),
				zap.Error(err),
			)
			// Continue to fetch from source on unmarshal error
		} else {
			// cs.logger.Debug(
			// 	"Period info cache hit",
			// 	zap.Int32("period_id", periodID),
			// )
			return &periodInfo, nil
		}
	} else if err != redis.Nil {
		// Redis error (not miss), log but continue
		cs.logger.Warn(
			"Redis get failed",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
	}

	// Cache miss or error - fetch from repository
	periodInfo, err := cs.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get period info from repository: %w", err)
	}

	// Store in cache with TTL
	data, err := json.Marshal(periodInfo)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal period info for caching",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
		// Return the data even if caching fails
		return periodInfo, nil
	}

	if err := cs.redisClient.Set(ctx, cacheKey, data, PeriodInfoCacheTTL).Err(); err != nil {
		cs.logger.Warn(
			"Failed to cache period info",
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
		// Don't fail the request if caching fails
	} else {
		// cs.logger.Debug(
		// 	"Period info cached successfully",
		// 	zap.Int32("period_id", periodID),
		// 	zap.Duration("ttl", PeriodInfoCacheTTL),
		// )
	}

	return periodInfo, nil
}

// InvalidatePeriodInfo removes period info from cache
func (cs *cacheService) InvalidatePeriodInfo(ctx context.Context, periodID int32) error {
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

	// cs.logger.Debug(
	// 	"Period info cache invalidated",
	// 	zap.Int32("period_id", periodID),
	// )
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
		if err := json.Unmarshal([]byte(cachedData), &semester); err != nil {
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
	data, err := json.Marshal(semester)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal semester info for caching",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		// Return the data even if caching fails
		return semester, nil
	}

	if err := cs.redisClient.Set(ctx, cacheKey, data, SemesterInfoCacheTTL).Err(); err != nil {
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
		// 	zap.Duration("ttl", SemesterInfoCacheTTL),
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
		if err := json.Unmarshal([]byte(cachedData), &periodDTOs); err != nil {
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
	data, err := json.Marshal(periodDTOs)
	if err != nil {
		cs.logger.Warn(
			"Failed to marshal registration periods DTOs for caching",
			zap.Error(err),
		)
		return periodDTOs, nil
	}

	if err := cs.redisClient.Set(ctx, registrationPeriodsKey, data, RegistrationPeriodsCacheTTL).Err(); err != nil {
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
			if err := json.Unmarshal([]byte(cachedData), &result); err != nil {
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
		data, err := json.Marshal(result)
		if err != nil {
			cs.logger.Warn(
				"Failed to marshal registration periods filtered for caching",
				zap.Error(err),
			)
			return result, nil
		}

		if err := cs.redisClient.Set(ctx, cacheKey, data, RegistrationPeriodsFilteredCacheTTL).Err(); err != nil {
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

	// Build pattern: reg_periods:sem_{id}:*
	pattern := fmt.Sprintf("%s:sem_%d:*", registrationPeriodsFilteredKeyPrefix, semesterID)

	// Use SCAN to find matching keys and delete them
	iter := cs.redisClient.Scan(ctx, 0, pattern, 0).Iterator()
	var deletedCount int64 = 0

	for iter.Next(ctx) {
		key := iter.Val()
		if err := cs.redisClient.Del(ctx, key).Err(); err != nil {
			cs.logger.Warn(
				"Failed to delete cache key",
				zap.String("key", key),
				zap.Error(err),
			)
		} else {
			deletedCount++
		}
	}

	if err := iter.Err(); err != nil {
		cs.logger.Warn(
			"Failed to scan cache keys",
			zap.Int32("semester_id", semesterID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("failed to invalidate cache pattern: %w", err))
	}

	if deletedCount > 0 {
		cs.logger.Info(
			"Invalidated registration periods cache",
			zap.Int32("semester_id", semesterID),
			zap.Int64("deleted_keys", deletedCount),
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