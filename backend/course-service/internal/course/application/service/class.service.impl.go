package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"net/http"
	"sort"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	service "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/serialization"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/bitmask"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

// Pre-allocate sentinel bytes to avoid string conversion on every cache comparison
var notFoundSentinelBytesClass = []byte(cache.NotFoundSentinel)

type sClassService struct {
	config                setting.Config
	classRepo             repo.ClassRepository
	classDomainService    service.IClassDomainService
	scheduleRepo          repo.ScheduleRepository
	scheduleService       IScheduleService
	authClient            client.IAuthClient
	registrationClient    client.IRegistrationClient
	logger                *zap.Logger
	redisClient           *redis.Client
	singleflight          singleflight.Group
	cacheExecutor         *cache.AsyncCacheExecutor
	studentCourseTermRepo repo.StudentCourseTermRepository
	prerequisiteRepo      repo.PrerequisiteRepository
}

// invalidateClassCacheOnCreate invalidates class list cache when a new class is created
// Cache Keys Invalidated:
//   - classes:course:list:{courseID} (list changes when new class added)
func (s *sClassService) invalidateClassCacheOnCreate(ctx context.Context, courseID int32) {
	// Execute synchronously to ensure read-your-own-writes consistency
	invalidateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	var err error
	for i := 0; i < 2; i++ {
		err = s.redisClient.Del(invalidateCtx, cache.BuildClassesListKey(courseID)).Err()
		if err == nil {
			break
		}
		s.logger.Warn("retrying cache invalidation on create", zap.Int32("course_id", courseID), zap.Int("attempt", i+1), zap.Error(err))
	}
	if err != nil {
		s.logger.Error("failed cache invalidation on create after retry", zap.Int32("course_id", courseID), zap.Error(err))
	}
}

// invalidateClassCacheOnUpdate invalidates class summary, details, and list caches when class is updated
// Cache Keys Invalidated:
//   - class:summary:{classID} (summary changes)
//   - class:details:{classID} (details change)
//   - classes:course:list:{courseID} (list shows updated class)
//   - classfact:{classID} (Tier 1 enrollment cache)
func (s *sClassService) invalidateClassCacheOnUpdate(ctx context.Context, classID int32, courseID int32) {
	// Execute synchronously to ensure read-your-own-writes consistency
	invalidateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	script := `
redis.call('DEL', KEYS[1])  -- class:summary:{id}
redis.call('DEL', KEYS[2])  -- class:details:{id}
redis.call('DEL', KEYS[3])  -- classes:course:list:{courseId}
redis.call('DEL', KEYS[4])  -- classfact:{id}
return 1
`
	var err error
	for i := 0; i < 2; i++ {
		_, err = s.redisClient.Eval(invalidateCtx, script, []string{
			cache.BuildClassSummaryKey(classID), // Use-case 1: GetClassById
			cache.BuildClassDetailsKey(classID), // Use-case 2: GetClassDetails
			cache.BuildClassesListKey(courseID), // Use-case 3: GetClassesByCourseID
			cache.BuildClassFactKey(classID),    // Tier 1: Enrollment facts cache
		}).Result()
		if err == nil {
			break
		}
		s.logger.Warn("retrying cache invalidation on update", zap.Int32("class_id", classID), zap.Int32("course_id", courseID), zap.Int("attempt", i+1), zap.Error(err))
	}
	if err != nil {
		s.logger.Error("failed cache invalidation on update after retry", zap.Error(err), zap.Int32("class_id", classID), zap.Int32("course_id", courseID))
	}
}

// invalidateClassCacheOnDelete invalidates class summary, details, and list caches when class is deleted
// Cache Keys Invalidated:
//   - class:summary:{classID} (class no longer exists)
//   - class:details:{classID} (class no longer exists)
//   - classes:course:list:{courseID} (list shorter)
//   - schedules:classes:{classID} (orphaned schedules)
//   - classfact:{classID} (Tier 1 enrollment cache)
func (s *sClassService) invalidateClassCacheOnDelete(ctx context.Context, classID int32, courseID int32) {
	// Execute synchronously to ensure read-your-own-writes consistency
	invalidateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	script := `
redis.call('DEL', KEYS[1])  -- class:summary:{id}
redis.call('DEL', KEYS[2])  -- class:details:{id}
redis.call('DEL', KEYS[3])  -- classes:course:list:{courseId}
redis.call('DEL', KEYS[4])  -- schedules:classes:{classId}
redis.call('DEL', KEYS[5])  -- classfact:{id}
return 1
`
	var err error
	for i := 0; i < 2; i++ {
		_, err = s.redisClient.Eval(invalidateCtx, script, []string{
			cache.BuildClassSummaryKey(classID),                // Use-case 1: GetClassById
			cache.BuildClassDetailsKey(classID),                // Use-case 2: GetClassDetails
			cache.BuildClassesListKey(courseID),                // Use-case 3: GetClassesByCourseID
			cache.BuildSchedulesByClassesKey([]int32{classID}), // Orphaned schedules
			cache.BuildClassFactKey(classID),                   // Tier 1: Enrollment facts cache
		}).Result()
		if err == nil {
			break
		}
		s.logger.Warn("retrying cache invalidation on delete", zap.Int32("class_id", classID), zap.Int32("course_id", courseID), zap.Int("attempt", i+1), zap.Error(err))
	}
	if err != nil {
		s.logger.Error("failed cache invalidation on delete after retry", zap.Error(err), zap.Int32("class_id", classID), zap.Int32("course_id", courseID))
	}
}

// GetClassById implements IClassService.
// NEW CACHE ARCHITECTURE:
//   - Cache Key: class:summary:{classID} (use-case specific)
//   - Singleflight Key: class-summary-{classID} (prevents cross-use-case blocking)
//   - TTL: 30 minutes (ClassSummaryTTL - lightweight, stable)
//   - Payload: ClassID, Instructor, Capacity + FULL Schedules (no extra call needed)
func (s *sClassService) GetClassById(ctx context.Context, classID int32) (output *dto.GetClassRes, err error) {
	redisCacheKey := cache.BuildClassSummaryKey(classID)        // class:summary:{id}
	singleflightKey := fmt.Sprintf("class-summary-%d", classID) // Use-case scoped singleflight

	// ========== CACHE HIT ==========
	cachedData, err := s.redisClient.Get(ctx, redisCacheKey).Bytes()
	if err == nil {
		// Negative cache: NOT_FOUND sentinel
		if bytes.Equal(cachedData, notFoundSentinelBytesClass) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}

		// Decode cached class summary WITH schedules
		var cachedModel cache.CacheableClassSummaryWithSchedules
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		decodeErr := decoder.Decode(&cachedModel)
		if decodeErr == nil {
			// Fetch enrollment count from registration service (not cached - hot row)
			enrollmentCount := int32(0)
			enrollmentCounts, err := s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
				ClassIDs: []int32{classID},
			})
			if err == nil && enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
				if count, exists := enrollmentCounts.Enrollments[classID]; exists {
					enrollmentCount = count
				}
			} else if err != nil {
				s.logger.Warn("Failed to fetch enrollment count from registration service", zap.Int32("class_id", classID), zap.Error(err))
			}

			// Build DTO from cache but with fresh enrollment count
			classRes := buildGetClassResFromCache(&cachedModel)
			classRes.ClassEnrollment = enrollmentCount
			return classRes, nil
		}
		// Corrupted entry - delete and proceed to singleflight
		s.logger.Warn("Failed to unmarshal cached class summary",
			zap.Int32("class_id", classID), zap.Error(decodeErr))
		_ = s.redisClient.Del(ctx, redisCacheKey).Err()
	} else if err != redis.Nil {
		s.logger.Error("Redis error on GET", zap.Error(err), zap.Int32("class_id", classID))
	}

	// ========== CACHE MISS: Singleflight prevents stampede per use-case ==========
	result, err, _ := s.singleflight.Do(singleflightKey, func() (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in singleflight classRepo.GetClassById", zap.Any("panic", r))
			}
		}()

		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()

		// Query DB
		classEntity, err := s.classRepo.GetClassById(dbCtx, classID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				// Negative cache with jitter
				s.cacheExecutor.Do(ctx, func(asyncCtx context.Context) error {
					_ = s.redisClient.Set(asyncCtx, redisCacheKey, notFoundSentinelBytesClass, cache.AddJitter(cache.NotFoundTTL)).Err()
					return nil
				})
				return nil, nil
			}
			return nil, err
		}

		if classEntity == nil {
			s.cacheExecutor.Do(ctx, func(asyncCtx context.Context) error {
				_ = s.redisClient.Set(asyncCtx, redisCacheKey, notFoundSentinelBytesClass, cache.AddJitter(cache.NotFoundTTL)).Err()
				return nil
			})
			return nil, nil
		}

		return classEntity, nil
	})

	if err != nil {
		s.logger.Error("Failed to fetch class by ID", zap.Error(err))
		return nil, err
	}

	if result == nil {
		return nil, response.NewAPIError(
			http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
			map[string]any{"class_id": classID},
		)
	}

	classEntity, ok := result.(*entity.Class)
	if !ok {
		return nil, errors.New("unexpected singleflight result type for get class by id")
	}

	// Fetch schedules for this class (required for complete response)
	var schedules []dto.GetScheduleRes
	schedulesRes, err := s.scheduleService.GetSchedulesByClassIDs(ctx, []int32{classID})
	if err != nil {
		s.logger.Warn("Failed to fetch schedules for class", zap.Int32("class_id", classID), zap.Error(err))
		schedules = make([]dto.GetScheduleRes, 0)
	} else if schedulesRes != nil && len(schedulesRes.Schedules) > 0 {
		schedules = schedulesRes.Schedules
	} else {
		schedules = make([]dto.GetScheduleRes, 0)
	}

	// Build DTO with schedules (enrollment will be fetched separately, not cached)
	classRes := &dto.GetClassRes{
		ClassID:              classEntity.ClassID,
		SemesterID:           classEntity.SemesterID,
		CourseID:             classEntity.CourseID,
		ClassSemester:        classEntity.ClassSemester,
		GroupClass:           classEntity.GroupClass,
		RoomID:               classEntity.RoomID,
		Language:             classEntity.Language,
		TheoryLecturer:       classEntity.TheoryLecturer,
		PracticeLecturer:     classEntity.PracticeLecturer,
		PracticeRoomID:       classEntity.PracticeRoomID,
		TheoryCapacity:       classEntity.TheoryCapacity,
		PracticeCapacity:     classEntity.PracticeCapacity,
		ClassEnrollment:      0, // Will be filled by caller from registration service
		TheoryInstructorID:   classEntity.TheoryInstructorID,
		PracticeInstructorID: classEntity.PracticeInstructorID,
		Schedules:            schedules,
	}

	// Build cache model with embedded schedules (enrollment NOT cached - hot row)
	cacheModel := convertDTOToCacheSummary(classRes)

	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)

	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(cacheModel); err == nil {
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, redisCacheKey, cachedBytes, cache.AddJitter(cache.ClassSummaryTTL)).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_class_summary", err)
			}
			return nil
		})
	} else {
		s.logger.Error("Failed to marshal class summary for cache", zap.Error(err))
	}

	// Fetch enrollment count from registration service (not cached - hot row)
	enrollmentCount := int32(0)
	enrollmentCounts, err := s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
		ClassIDs: []int32{classID},
	})
	if err == nil && enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
		if count, exists := enrollmentCounts.Enrollments[classID]; exists {
			enrollmentCount = count
		}
	} else if err != nil {
		s.logger.Warn("Failed to fetch enrollment count from registration service", zap.Int32("class_id", classID), zap.Error(err))
	}
	classRes.ClassEnrollment = enrollmentCount

	return classRes, nil
}

// CreateClass implements IClassService.
func (s *sClassService) CreateClass(ctx context.Context, in *dto.CreateClassReq) (output *dto.CreateClassRes, err error) {
	// Set default values if not provided
	language := in.Language
	if in.Language == "" {
		language = "Vietnamese"
	}

	result, err := s.classRepo.CreateClass(ctx, &entity.Class{
		SemesterID:           in.SemesterID,
		CourseID:             in.CourseID,
		ClassSemester:        in.ClassSemester,
		GroupClass:           in.GroupClass,
		RoomID:               in.RoomID,
		Language:             language,
		TheoryLecturer:       in.TheoryLecturer,
		PracticeLecturer:     in.PracticeLecturer,
		PracticeRoomID:       in.PracticeRoomID,
		TheoryCapacity:       in.TheoryCapacity,
		PracticeCapacity:     in.PracticeCapacity,
		TheoryInstructorID:   in.TheoryInstructorID,
		PracticeInstructorID: in.PracticeInstructorID,
	})
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create class: %w", err))
	}

	// INVALIDATE CACHE: xóa cache danh sách classes của course (non-blocking)
	s.invalidateClassCacheOnCreate(ctx, result.CourseID)

	// SYNC SHARDS: khởi tạo shards cho class vừa tạo trong registration service (non-blocking)
	go func() {
		syncCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := s.registrationClient.InitializeClassShards(syncCtx, &registration.InitializeClassShardsRequest{
			ClassID:       result.ClassID,
			TotalCapacity: result.TheoryCapacity,
		})
		if err != nil {
			s.logger.Warn("Failed to initialize class shards in registration service",
				zap.Int32("class_id", result.ClassID),
				zap.Int32("theory_capacity", result.TheoryCapacity),
				zap.Error(err),
			)
		}
	}()

	return &dto.CreateClassRes{
		ClassID:              result.ClassID,
		SemesterID:           result.SemesterID,
		CourseID:             result.CourseID,
		ClassSemester:        result.ClassSemester,
		GroupClass:           result.GroupClass,
		RoomID:               result.RoomID,
		Language:             result.Language,
		TheoryLecturer:       result.TheoryLecturer,
		PracticeLecturer:     result.PracticeLecturer,
		PracticeRoomID:       result.PracticeRoomID,
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   result.TheoryInstructorID,
		PracticeInstructorID: result.PracticeInstructorID,
		CreatedAt:            result.CreatedAt,
		UpdatedAt:            result.UpdatedAt,
	}, nil
}

// DeleteClass implements IClassService.
func (s *sClassService) DeleteClass(ctx context.Context, classID int32) (err error) {
	// Lấy class trước để biết courseID trước khi xóa
	class, err := s.classRepo.GetClassById(ctx, classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return response.NewInternalServerError(fmt.Errorf("get class before delete: %w", err))
	}

	if err := s.classRepo.DeleteClass(ctx, classID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return response.NewInternalServerError(fmt.Errorf("delete class: %w", err))
	}

	// INVALIDATE CACHE: xóa cache của class và danh sách classes của course
	s.invalidateClassCacheOnDelete(ctx, classID, class.CourseID)

	return nil
}

// UpdateClass implements IClassService.
func (s *sClassService) UpdateClass(ctx context.Context, in *dto.UpdateClassReq) (output *dto.UpdateClassRes, err error) {
	// 1. Get existing class first
	existingClass, err := s.classRepo.GetClassById(ctx, in.ClassID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": in.ClassID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get class before update: %w", err))
	}

	// 2. Update DB with new values (only non-nil fields)
	updateClass := &entity.Class{
		ClassID:              in.ClassID,
		SemesterID:           existingClass.SemesterID,
		CourseID:             existingClass.CourseID,
		ClassSemester:        existingClass.ClassSemester,
		GroupClass:           existingClass.GroupClass,
		RoomID:               utils.DerefInt32(in.RoomID, existingClass.RoomID),
		Language:             utils.DerefString(utils.NullableString(in.Language), existingClass.Language),
		TheoryLecturer:       utils.DerefString(in.TheoryLecturer, existingClass.TheoryLecturer),
		PracticeLecturer:     utils.DerefString(in.PracticeLecturer, existingClass.PracticeLecturer),
		PracticeRoomID:       utils.DerefInt32(in.PracticeRoomID, existingClass.PracticeRoomID),
		TheoryCapacity:       utils.DerefInt32(in.TheoryCapacity, existingClass.TheoryCapacity),
		PracticeCapacity:     utils.DerefInt32(in.PracticeCapacity, existingClass.PracticeCapacity),
		TheoryInstructorID:   utils.DerefString(in.TheoryInstructorID, existingClass.TheoryInstructorID),
		PracticeInstructorID: utils.DerefString(in.PracticeInstructorID, existingClass.PracticeInstructorID),
		CreatedAt:            existingClass.CreatedAt,
		UpdatedAt:            existingClass.UpdatedAt,
	}

	result, err := s.classRepo.UpdateClass(ctx, updateClass)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": in.ClassID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("update class: %w", err))
	}

	// 3. INVALIDATE CACHE: xóa cache chi tiết class và danh sách classes của course
	s.invalidateClassCacheOnUpdate(ctx, result.ClassID, result.CourseID)

	// Return success code and updated class details
	return &dto.UpdateClassRes{
		ClassID:              result.ClassID,
		SemesterID:           result.SemesterID,
		CourseID:             result.CourseID,
		ClassSemester:        result.ClassSemester,
		GroupClass:           result.GroupClass,
		RoomID:               result.RoomID,
		Language:             result.Language,
		TheoryLecturer:       result.TheoryLecturer,
		PracticeLecturer:     result.PracticeLecturer,
		PracticeRoomID:       result.PracticeRoomID,
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   result.TheoryInstructorID,
		PracticeInstructorID: result.PracticeInstructorID,
		CreatedAt:            result.CreatedAt,
		UpdatedAt:            result.UpdatedAt,
	}, nil
}

func (s *sClassService) GetClassesByCourseID(ctx context.Context, courseID int32) (output []*dto.GetClassRes, err error) {
	redisCacheKey := cache.BuildClassesListKey(courseID)      // classes:course:list:{courseID}
	singleflightKey := fmt.Sprintf("class-list-%d", courseID) // Use-case scoped singleflight

	// ========== STEP 1: CACHE HIT - Return full response directly ==========
	cachedData, err := s.redisClient.Get(ctx, redisCacheKey).Bytes()
	if err == nil {
		var dtoClasses []*dto.GetClassRes
		if err := serialization.JSON.Unmarshal(cachedData, &dtoClasses); err == nil {
			// async refresh TTL
			s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
				return s.redisClient.Expire(ctxAsync, redisCacheKey, cache.ClassesListTTL).Err()
			})

			// Fetch enrollment counts from cache or registration service
			if len(dtoClasses) > 0 {
				classIDs := make([]int32, 0, len(dtoClasses))
				for _, class := range dtoClasses {
					classIDs = append(classIDs, class.ClassID)
				}

				// Try cache first
				enrollmentCacheKey := cache.BuildEnrollmentCountsCacheKey(courseID)
				var enrollmentCounts *registration.GetClassEnrollmentCountsResponse
				cachedEnrollmentData, err := s.redisClient.Get(ctx, enrollmentCacheKey).Bytes()
				if err == nil {
					// Cache hit
					if err := serialization.JSON.Unmarshal(cachedEnrollmentData, &enrollmentCounts); err == nil {
						// Update classes with cached enrollment counts
						if enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
							for _, class := range dtoClasses {
								if count, exists := enrollmentCounts.Enrollments[class.ClassID]; exists {
									class.ClassEnrollment = count
								}
							}
						}
						return dtoClasses, nil
					}
					// Corrupted cache, continue to fetch from service
				}

				// Cache miss or error - fetch from registration service
				enrollmentCounts, err = s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
					ClassIDs: classIDs,
				})
				if err != nil {
					s.logger.Warn("Failed to fetch enrollment counts from registration service", zap.Error(err))
					// Continue with default enrollment counts (0 if not present)
				} else if enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
					// Cache enrollment counts async (30 second TTL)
					s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
						if data, err := serialization.JSON.Marshal(enrollmentCounts); err == nil {
							return s.redisClient.Set(ctxAsync, enrollmentCacheKey, data, cache.AddJitter(cache.EnrollmentCountsTTL)).Err()
						}
						return nil
					})

					// Update classes with enrollment counts
					for _, class := range dtoClasses {
						if count, exists := enrollmentCounts.Enrollments[class.ClassID]; exists {
							class.ClassEnrollment = count
						}
					}
				}
			}

			return dtoClasses, nil
		}

		// Corrupted cache entry - delete and proceed to DB query
		s.logger.Warn("Failed to unmarshal cached classes data, deleting cache key",
			zap.String("cache_key", redisCacheKey), zap.Error(err))
		_ = s.redisClient.Del(ctx, redisCacheKey).Err()
	} else if err != redis.Nil {
		// Redis error (not "key not found") - log but continue to DB
		s.logger.Error("Redis error on GET", zap.Error(err), zap.String("cache_key", redisCacheKey))
	}

	// ========== STEP 2: CACHE MISS - OPTIMIZED: Single JOIN query via singleflight ==========
	result, err, _ := s.singleflight.Do(singleflightKey, func() (interface{}, error) {
		// OPTIMIZED: Single database query with JOIN to fetch classes and schedules
		classesWithSchedules, err := s.classRepo.GetClassesWithSchedulesByCourse(ctx, courseID)
		if err != nil {
			return nil, err
		}

		// Empty result: cache NOT_FOUND sentinel to avoid repeated DB queries
		if len(classesWithSchedules) == 0 {
			_ = s.redisClient.Set(ctx, redisCacheKey, notFoundSentinelBytesClass, cache.NotFoundTTL).Err()
			return nil, nil
		}

		// JOIN query returns cartesian product: one row per (class, schedule) pair
		classMap := make(map[int32]*dto.GetClassRes)
		cacheModelMap := make(map[int32]*cache.CacheableClassFullInList)

		for _, row := range classesWithSchedules {
			classID := row.Class.ClassID

			// Initialize class entry if not exists
			if _, exists := classMap[classID]; !exists {
				classRes := &dto.GetClassRes{
					ClassID:              row.Class.ClassID,
					SemesterID:           row.Class.SemesterID,
					CourseID:             row.Class.CourseID,
					ClassSemester:        row.Class.ClassSemester,
					GroupClass:           row.Class.GroupClass,
					RoomID:               row.Class.RoomID,
					Language:             row.Class.Language,
					TheoryLecturer:       row.Class.TheoryLecturer,
					PracticeLecturer:     row.Class.PracticeLecturer,
					PracticeRoomID:       row.Class.PracticeRoomID,
					TheoryCapacity:       row.Class.TheoryCapacity,
					PracticeCapacity:     row.Class.PracticeCapacity,
					TheoryInstructorID:   row.Class.TheoryInstructorID,
					PracticeInstructorID: row.Class.PracticeInstructorID,
					// CreatedAt:            row.Class.CreatedAt,
					// UpdatedAt:            row.Class.UpdatedAt,
					Schedules: make([]dto.GetScheduleRes, 0),
				}
				classMap[classID] = classRes

				cacheModelMap[classID] = &cache.CacheableClassFullInList{
					ClassID:              row.Class.ClassID,
					SemesterID:           row.Class.SemesterID,
					CourseID:             row.Class.CourseID,
					ClassSemester:        row.Class.ClassSemester,
					GroupClass:           row.Class.GroupClass,
					RoomID:               row.Class.RoomID,
					Language:             row.Class.Language,
					TheoryLecturer:       row.Class.TheoryLecturer,
					PracticeLecturer:     row.Class.PracticeLecturer,
					PracticeRoomID:       row.Class.PracticeRoomID,
					TheoryCapacity:       row.Class.TheoryCapacity,
					PracticeCapacity:     row.Class.PracticeCapacity,
					TheoryInstructorID:   row.Class.TheoryInstructorID,
					PracticeInstructorID: row.Class.PracticeInstructorID,
					// CreatedAt:            row.Class.CreatedAt.Format(time.RFC3339),
					// UpdatedAt:            row.Class.UpdatedAt.Format(time.RFC3339),
					Schedules: make([]cache.CacheableScheduleSummary, 0),
				}
			}

			// Add schedule if exists (LEFT JOIN may have NULL schedules for classes without schedules)
			if row.Schedule != nil && row.Schedule.ScheduleID > 0 {
				classMap[classID].Schedules = append(classMap[classID].Schedules, dto.GetScheduleRes{
					ScheduleID:   row.Schedule.ScheduleID,
					ClassID:      row.Schedule.ClassID,
					SubjectID:    row.Schedule.SubjectID,
					SubjectTitle: row.Schedule.SubjectTitle,
					ClassGroup:   row.Schedule.ClassGroup,
					DayOfWeek:    row.Schedule.DayOfWeek,
					PeriodStart:  row.Schedule.PeriodStart,
					PeriodEnd:    row.Schedule.PeriodEnd,
					RoomID:       row.Schedule.RoomID,
					RoomName:     row.Schedule.RoomName,
					RoomBuilding: row.Schedule.RoomBuilding,
					Campus:       row.Schedule.Campus,
					Weeks:        row.Schedule.Weeks,
					WeeksMask:    row.Schedule.WeeksMask,
				})

				cacheModelMap[classID].Schedules = append(cacheModelMap[classID].Schedules,
					cache.CacheableScheduleSummary{
						ScheduleID:   row.Schedule.ScheduleID,
						ClassID:      row.Schedule.ClassID,
						SubjectID:    row.Schedule.SubjectID,
						SubjectTitle: row.Schedule.SubjectTitle,
						ClassGroup:   row.Schedule.ClassGroup,
						DayOfWeek:    row.Schedule.DayOfWeek,
						PeriodStart:  row.Schedule.PeriodStart,
						PeriodEnd:    row.Schedule.PeriodEnd,
						RoomID:       row.Schedule.RoomID,
						RoomName:     row.Schedule.RoomName,
						RoomBuilding: row.Schedule.RoomBuilding,
						Campus:       row.Schedule.Campus,
						Weeks:        row.Schedule.Weeks,
						WeeksMask:    row.Schedule.WeeksMask,
					})
			}
		}

		// Fetch enrollment counts from Registration Service
		classIDs := make([]int32, 0, len(classMap))
		for id := range classMap {
			classIDs = append(classIDs, id)
		}

		if len(classIDs) > 0 {
			enrollmentCounts, err := s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
				ClassIDs: classIDs,
			})
			if err != nil {
				s.logger.Warn("Failed to fetch enrollment counts", zap.Error(err))
				// Continue without enrollment counts (default 0)
			} else if enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
				for classID, count := range enrollmentCounts.Enrollments {
					if class, ok := classMap[classID]; ok {
						class.ClassEnrollment = count
					}
					if cacheModel, ok := cacheModelMap[classID]; ok {
						cacheModel.ClassEnrollment = count
					}
				}

				// Cache enrollment counts async (30 second TTL)
				enrollmentCacheKey := cache.BuildEnrollmentCountsCacheKey(courseID)
				s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
					if data, err := serialization.JSON.Marshal(enrollmentCounts); err == nil {
						return s.redisClient.Set(ctxAsync, enrollmentCacheKey, data, cache.AddJitter(cache.EnrollmentCountsTTL)).Err()
					}
					return nil
				})
			}
		}

		// Convert map to ordered slice
		dtoClasses := make([]*dto.GetClassRes, 0, len(classMap))
		ids := make([]int32, 0, len(classMap))
		for id := range classMap {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			dtoClasses = append(dtoClasses, classMap[id])
		}
		// for _, class := range classMap {
		// 	dtoClasses = append(dtoClasses, class)
		// }

		// Build cache model
		// cacheModel := cache.CacheableClassesListFullResponse{
		// 	Classes: make([]cache.CacheableClassFullInList, 0, len(cacheModelMap)),
		// }
		// for _, class := range cacheModelMap {
		// 	cacheModel.Classes = append(cacheModel.Classes, *class)
		// }

		// Cache full response (non-blocking async write)
		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)

		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(dtoClasses); err != nil {
			s.logger.Error("Failed to marshal classes list for cache", zap.Error(err))
			return dtoClasses, nil
		}

		cachedBytes := append([]byte(nil), buf.Bytes()...)
		// copy(cachedBytes, buf.Bytes())

		// ASYNC WRITE: Non-blocking, no TTL failure in response
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, redisCacheKey, cachedBytes, cache.AddJitter(cache.ClassesListTTL)).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_classes_by_course_optimized", err)
			}
			return nil
		})

		return dtoClasses, nil
	})

	// ========== STEP 3: Handle singleflight result ==========
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get classes by course optimized: %w", err))
	}

	if result == nil {
		return []*dto.GetClassRes{}, nil
	}

	out, ok := result.([]*dto.GetClassRes)
	if !ok {
		return nil, response.NewInternalServerError(errors.New("type assertion failed for classes list"))
	}

	return out, nil
}

// GetClassDetails implements IClassService.
func (s *sClassService) GetClassDetails(ctx context.Context, classID int32) (output *dto.ClassDetailsRes, err error) {
	redisCacheKey := cache.BuildClassDetailsKey(classID)        // class:details:{classID}
	singleflightKey := fmt.Sprintf("class-details-%d", classID) // Use-case scoped singleflight

	// ========== CACHE HIT ==========
	cachedData, err := s.redisClient.Get(ctx, redisCacheKey).Bytes()
	if err == nil {
		// Negative cache: NOT_FOUND sentinel
		if bytes.Equal(cachedData, notFoundSentinelBytesClass) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}

		// Decode cached class full details (with SubjectID, SubjectName, etc.)
		var cachedModel cache.CacheableClassFullDetails
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		decodeErr := decoder.Decode(&cachedModel)
		if decodeErr == nil {
			// Build response from cache
			classRes := buildClassDetailsResFromCache(&cachedModel)

			// Fetch enrollment count from registration service (not cached - hot row)
			enrollmentCount := int32(0)
			enrollmentCounts, err := s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
				ClassIDs: []int32{classID},
			})
			if err == nil && enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
				if count, exists := enrollmentCounts.Enrollments[classID]; exists {
					enrollmentCount = count
				}
			} else if err != nil {
				s.logger.Warn("Failed to fetch enrollment count from registration service", zap.Int32("class_id", classID), zap.Error(err))
			}
			classRes.ClassEnrollment = enrollmentCount

			return classRes, nil
		}
		// Corrupted entry - delete and proceed to singleflight
		s.logger.Warn("Failed to unmarshal cached class details",
			zap.Int32("class_id", classID), zap.Error(decodeErr))
		_ = s.redisClient.Del(ctx, redisCacheKey).Err()
	} else if err != redis.Nil {
		s.logger.Error("Redis error on GET", zap.Error(err), zap.Int32("class_id", classID))
	}

	// ========== CACHE MISS: Singleflight prevents stampede per use-case ==========
	result, err, _ := s.singleflight.Do(singleflightKey, func() (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in singleflight classRepo.GetClassWithDetails", zap.Any("panic", r))
			}
		}()

		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()

		// Query DB with full details including subject info
		classEntity, err := s.classRepo.GetClassWithDetails(dbCtx, classID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				// Negative cache for 1 minute
				s.cacheExecutor.Do(ctx, func(asyncCtx context.Context) error {
					_ = s.redisClient.Set(asyncCtx, redisCacheKey, notFoundSentinelBytesClass, cache.AddJitter(cache.NotFoundTTL)).Err()
					return nil
				})
				return nil, nil
			}
			return nil, err
		}

		if classEntity == nil {
			s.cacheExecutor.Do(ctx, func(asyncCtx context.Context) error {
				_ = s.redisClient.Set(asyncCtx, redisCacheKey, notFoundSentinelBytesClass, cache.AddJitter(cache.NotFoundTTL)).Err()
				return nil
			})
			return nil, nil
		}

		return classEntity, nil
	})

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get class details: %w", err))
	}

	if result == nil {
		return nil, response.NewNotFoundError("class")
	}

	classEntity, ok := result.(*entity.ClassDetails)
	if !ok {
		return nil, response.NewInternalServerError(errors.New("type assertion failed for class details"))
	}

	// ========== OPTIMIZATION: Parallel fetch schedules + enrollment count outside singleflight ==========
	// Avoid sequential RPC calls; use goroutines to fetch in parallel
	var scheduleRes []dto.GetScheduleRes
	var enrollmentCount int32

	// Channel to collect results from goroutines
	type parallelResult struct {
		schedules  []*entity.Schedule
		enrollment int32
		schedErr   error
		enrollErr  error
	}
	resultChan := make(chan parallelResult, 1)

	// Launch parallel goroutines
	go func() {
		var schedules []*entity.Schedule
		var enrollment int32
		var schedErr, enrollErr error

		// Fetch schedules
		schedulesPtr, err := s.scheduleRepo.GetSchedulesByClassIDs(ctx, []int32{classID})
		schedErr = err
		if schedulesPtr != nil {
			// Convert []entity.Schedule to []*entity.Schedule
			for _, schedule := range *schedulesPtr {
				schedCopy := schedule
				schedules = append(schedules, &schedCopy)
			}
		}

		// Fetch enrollment count
		enrollmentCounts, err := s.registrationClient.GetClassEnrollmentCounts(ctx, &registration.GetClassEnrollmentCountsRequest{
			ClassIDs: []int32{classID},
		})
		enrollErr = err
		if enrollmentCounts != nil && enrollmentCounts.Enrollments != nil {
			if count, exists := enrollmentCounts.Enrollments[classID]; exists {
				enrollment = count
			}
		}

		resultChan <- parallelResult{
			schedules:  schedules,
			enrollment: enrollment,
			schedErr:   schedErr,
			enrollErr:  enrollErr,
		}
	}()

	// Wait for parallel results
	parResult := <-resultChan
	if parResult.schedErr != nil {
		s.logger.Warn("Failed to get schedules for class", zap.Int32("class_id", classID), zap.Error(parResult.schedErr))
	}
	if parResult.enrollErr != nil {
		s.logger.Warn("Failed to fetch enrollment count", zap.Int32("class_id", classID), zap.Error(parResult.enrollErr))
	}

	// Convert schedules to DTO
	if parResult.schedules != nil {
		for _, schedule := range parResult.schedules {
			scheduleRes = append(scheduleRes, dto.GetScheduleRes{
				ScheduleID:   schedule.ScheduleID,
				ClassID:      schedule.ClassID,
				SubjectID:    schedule.SubjectID,
				ClassGroup:   schedule.ClassGroup,
				DayOfWeek:    schedule.DayOfWeek,
				PeriodStart:  schedule.PeriodStart,
				PeriodEnd:    schedule.PeriodEnd,
				RoomID:       schedule.RoomID,
				Campus:       schedule.Campus,
				Weeks:        schedule.Weeks,
				RoomName:     schedule.RoomName,
				RoomBuilding: schedule.RoomBuilding,
				SubjectTitle: schedule.SubjectTitle,
				WeeksMask:    schedule.WeeksMask,
			})
		}
	}
	enrollmentCount = parResult.enrollment

	// Build DTO response
	classRes := &dto.ClassDetailsRes{
		ClassId:              classEntity.ClassID,
		SubjectId:            classEntity.SubjectID,
		SubjectName:          classEntity.SubjectName,
		Language:             classEntity.Language,
		GroupClass:           classEntity.GroupClass,
		TheoryLecturer:       classEntity.TheoryLecturer,
		PracticeLecturer:     classEntity.PracticeLecturer,
		TheoryCapacity:       classEntity.TheoryCapacity,
		PracticeCapacity:     classEntity.PracticeCapacity,
		ClassEnrollment:      enrollmentCount,
		TheoryInstructorID:   classEntity.TheoryInstructorID,
		PracticeInstructorID: classEntity.PracticeInstructorID,
		Schedules:            scheduleRes,
	}

	// Build cache model with subject denormalization + schedules
	cacheModel := convertClassDetailsToCacheWithEnrollment(classEntity, enrollmentCount, scheduleRes)

	// ASYNC CACHE WRITE: Non-blocking, no TTL failure affects response
	buf := cache.AcquireBuffer()
	defer cache.ReleaseBuffer(buf)

	encoder := serialization.JSON.NewEncoder(buf)
	if err := encoder.Encode(cacheModel); err == nil {
		// Copy buffer before async write (buffer reused after defer)
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		// Non-blocking async write with 5-minute TTL (more volatile than summary)
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, redisCacheKey, cachedBytes, cache.AddJitter(cache.ClassDetailsTTL)).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_class_details", err)
			}
			return nil
		})
	} else {
		s.logger.Error("Failed to marshal class details for cache", zap.Error(err))
	}

	return classRes, nil
}

// convertClassDetailsToCache converts entity.ClassDetails to CacheableClassFullDetails (deprecated)
// Use convertClassDetailsToCacheWithEnrollment instead to include enrollment count + schedules
func convertClassDetailsToCache(entity *entity.ClassDetails) *cache.CacheableClassFullDetails {
	return convertClassDetailsToCacheWithEnrollment(entity, 0, nil)
}

// convertClassDetailsToCacheWithEnrollment converts entity.ClassDetails + enrollment count + schedules to CacheableClassFullDetails
func convertClassDetailsToCacheWithEnrollment(entity *entity.ClassDetails, enrollmentCount int32, schedules []dto.GetScheduleRes) *cache.CacheableClassFullDetails {
	if entity == nil {
		return nil
	}

	// Convert schedules DTO to cache model
	cacheSchedules := make([]cache.CacheableScheduleSummary, 0, len(schedules))
	for _, sched := range schedules {
		cacheSchedules = append(cacheSchedules, cache.CacheableScheduleSummary{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
			WeeksMask:    sched.WeeksMask,
		})
	}

	return &cache.CacheableClassFullDetails{
		ClassID:              entity.ClassID,
		SemesterID:           entity.SemesterID,
		CourseID:             entity.CourseID,
		ClassSemester:        entity.ClassSemester,
		GroupClass:           entity.GroupClass,
		RoomID:               entity.RoomID,
		Language:             entity.Language,
		TheoryLecturer:       entity.TheoryLecturer,
		PracticeLecturer:     entity.PracticeLecturer,
		PracticeRoomID:       entity.PracticeRoomID,
		TheoryCapacity:       entity.TheoryCapacity,
		PracticeCapacity:     entity.PracticeCapacity,
		EnrollmentCount:      enrollmentCount,
		TheoryInstructorID:   entity.TheoryInstructorID,
		PracticeInstructorID: entity.PracticeInstructorID,
		CreatedAt:            entity.CreatedAt.Format(time.RFC3339),
		UpdatedAt:            entity.UpdatedAt.Format(time.RFC3339),
		SubjectID:            entity.SubjectID,
		SubjectName:          entity.SubjectName,
		Schedules:            cacheSchedules,
	}
}

// buildClassDetailsResFromCache converts CacheableClassFullDetails back to DTO
func buildClassDetailsResFromCache(cached *cache.CacheableClassFullDetails) *dto.ClassDetailsRes {
	if cached == nil {
		return nil
	}

	// Convert cached schedules back to DTO
	var dtoSchedules []dto.GetScheduleRes
	if len(cached.Schedules) > 0 {
		dtoSchedules = make([]dto.GetScheduleRes, 0, len(cached.Schedules))
		for _, sched := range cached.Schedules {
			dtoSchedules = append(dtoSchedules, dto.GetScheduleRes{
				ScheduleID:   sched.ScheduleID,
				ClassID:      sched.ClassID,
				SubjectID:    sched.SubjectID,
				SubjectTitle: sched.SubjectTitle,
				ClassGroup:   sched.ClassGroup,
				DayOfWeek:    sched.DayOfWeek,
				PeriodStart:  sched.PeriodStart,
				PeriodEnd:    sched.PeriodEnd,
				RoomID:       sched.RoomID,
				RoomName:     sched.RoomName,
				RoomBuilding: sched.RoomBuilding,
				Campus:       sched.Campus,
				Weeks:        sched.Weeks,
				WeeksMask:    sched.WeeksMask,
			})
		}
	}

	return &dto.ClassDetailsRes{
		ClassId:              cached.ClassID,
		SubjectId:            cached.SubjectID,
		SubjectName:          cached.SubjectName,
		Language:             cached.Language,
		GroupClass:           cached.GroupClass,
		TheoryLecturer:       cached.TheoryLecturer,
		PracticeLecturer:     cached.PracticeLecturer,
		TheoryCapacity:       cached.TheoryCapacity,
		PracticeCapacity:     cached.PracticeCapacity,
		ClassEnrollment:      cached.EnrollmentCount,
		TheoryInstructorID:   cached.TheoryInstructorID,
		PracticeInstructorID: cached.PracticeInstructorID,
		Schedules:            dtoSchedules,
	}
}

func (s *sClassService) GetClassFact(ctx context.Context, classID int32) (*dto.ClassFactRes, error) {
	classFact, err := s.classRepo.GetClassFact(ctx, classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get class fact: %w", err))
	}

	return &dto.ClassFactRes{
		ClassID:          classFact.ClassID,
		TheoryCapacity:   classFact.TheoryCapacity,
		PracticeCapacity: classFact.PracticeCapacity,
		SubjectID:        classFact.SubjectID,
		SubjectCredits:   classFact.SubjectCredits,
		SubjectLevel:     classFact.SubjectLevel,
	}, nil
}

// GetSubjectsMaskByClassIDs returns the combined bitmask of subjects from given class IDs
// Used for computing RegisteringSubjectsMask for parallel prerequisite checking
func (s *sClassService) GetSubjectsMaskByClassIDs(ctx context.Context, classIDs []int32) (*repo.SubjectsMaskResult, error) {
	return s.classRepo.GetSubjectsBitmaskByClassIDs(ctx, classIDs)
}

// GetEnrollmentFacts returns ALL facts needed for enrollment validation in a single call
// This combines 4 separate queries executed in parallel with CACHING:
// 1. GetClassFact - class capacity, subject info (CACHED: 1h TTL)
// 2. GetStudentPassedSubjectsMask - student's passed subjects bitmask (CACHED: 5min TTL)
// 3. GetSubjectPrerequisiteMask - subject's prerequisite requirements (CACHED: 24h TTL)
// 4. GetSubjectsMaskByClassIDs - registering subjects mask (NO CACHE - dynamic per request)
//
// Performance: 4x reduction in gRPC round trips + cache reduces DB load
func (s *sClassService) GetEnrollmentFacts(ctx context.Context, studentID string, classID int32, existingClassIDs []int32) (*dto.EnrollmentFactsRes, error) {
	// s.logger.Debug("GetEnrollmentFacts START",
	// 	zap.String("student_id", studentID),
	// 	zap.Int32("class_id", classID),
	// 	zap.Int("existing_class_count", len(existingClassIDs)),
	// )

	var (
		classFact               *entity.ClassFact
		passedMask              []uint64
		passedIDs               []string
		totalCredits            float64
		prereqMasks             *repo.SubjectPrerequisiteMasks
		registeringSubjectsMask []uint64
	)

	// Use plain errgroup (no WithContext) to avoid context cancellation cascade:
	// if one goroutine fails, the others can still finish their work.
	var g errgroup.Group

	// Goroutine 1: Get class facts with caching (1h TTL)
	g.Go(func() error {
		// s.logger.Debug("GetEnrollmentFacts.Goroutine1: Starting getClassFactCached",
		// 	zap.Int32("class_id", classID),
		// )
		var err error
		classFact, err = s.getClassFactCached(ctx, classID)
		if err != nil {
			s.logger.Error("GetEnrollmentFacts.Goroutine1 FAILED",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			return fmt.Errorf("get class fact: %w", err)
		}
		// s.logger.Debug("GetEnrollmentFacts.Goroutine1 SUCCESS",
		// 	zap.Int32("class_id", classID),
		// 	zap.String("subject_id", classFact.SubjectID),
		// 	zap.Int16("subject_credits", classFact.SubjectCredits),
		// )
		return nil
	})

	// Goroutine 2: Get student's passed subjects mask with caching (5min TTL)
	g.Go(func() error {
		// s.logger.Debug("GetEnrollmentFacts.Goroutine2: Starting getStudentPassedMaskCached",
		// 	zap.String("student_id", studentID),
		// )
		var err error
		passedMask, passedIDs, totalCredits, err = s.getStudentPassedMaskCached(ctx, studentID)
		if err != nil {
			s.logger.Error("GetEnrollmentFacts.Goroutine2 FAILED",
				zap.String("student_id", studentID),
				zap.Error(err),
			)
			return fmt.Errorf("get student passed subjects: %w", err)
		}
		// s.logger.Debug("GetEnrollmentFacts.Goroutine2 SUCCESS",
		// 	zap.String("student_id", studentID),
		// 	zap.Int("passed_mask_words", len(passedMask)),
		// 	zap.Int("passed_count", len(passedIDs)),
		// 	zap.Float64("total_credits", totalCredits),
		// )
		return nil
	})

	// Goroutine 3: Get registering subjects mask (NO CACHE - depends on current enrollment)
	g.Go(func() error {
		// s.logger.Debug("GetEnrollmentFacts.Goroutine3: Starting GetSubjectsBitmaskByClassIDs",
		// 	zap.Int("existing_class_count", len(existingClassIDs)),
		// )
		if len(existingClassIDs) == 0 {
			// s.logger.Debug("GetEnrollmentFacts.Goroutine3: No existing classes, returning zero mask")
			return nil
		}
		result, err := s.classRepo.GetSubjectsBitmaskByClassIDs(ctx, existingClassIDs)
		if err != nil {
			// Non-fatal: log warning and continue with zero mask
			s.logger.Warn("GetEnrollmentFacts.Goroutine3 FAILED: GetSubjectsBitmaskByClassIDs failed, using zero mask",
				zap.Int("class_count", len(existingClassIDs)),
				zap.Error(err),
			)
			return nil
		}
		registeringSubjectsMask = result.SubjectsMask
		// s.logger.Debug("GetEnrollmentFacts.Goroutine3 SUCCESS",
		// 	zap.Int("class_count", len(existingClassIDs)),
		// 	zap.Int("registering_mask_words", len(registeringSubjectsMask)),
		// )
		return nil
	})

	// Wait for class fact to get subject_id, then fetch prerequisite masks
	if err := g.Wait(); err != nil {
		s.logger.Error("GetEnrollmentFacts: Parallel goroutines FAILED", zap.Error(err))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return nil, response.NewInternalServerError(err)
	}

	// Get subject prerequisite masks with caching (24h TTL)
	// s.logger.Debug("GetEnrollmentFacts: Starting getSubjectPrereqMaskCached",
	// 	zap.String("subject_id", classFact.SubjectID),
	// )
	prereqMasks, err := s.getSubjectPrereqMaskCached(ctx, classFact.SubjectID)
	if err != nil {
		// If no prerequisites, return empty masks
		if errors.Is(err, sql.ErrNoRows) {
			s.logger.Debug("GetEnrollmentFacts: No prerequisites found, using empty masks",
				zap.String("subject_id", classFact.SubjectID),
			)
			prereqMasks = &repo.SubjectPrerequisiteMasks{
				SubjectID:       classFact.SubjectID,
				BitmaskIndex:    0,
				RequiredMask:    nil,
				ParallelMask:    nil,
				RecommendedMask: nil,
			}
		} else if err == context.Canceled || err == context.DeadlineExceeded {
			// Client disconnected or deadline exceeded - log at DEBUG level
			// s.logger.Debug("GetEnrollmentFacts: Context canceled/deadline exceeded, returning empty masks",
			// 	zap.String("subject_id", classFact.SubjectID),
			// )
			// Return empty masks to allow graceful degradation
			prereqMasks = &repo.SubjectPrerequisiteMasks{
				SubjectID:       classFact.SubjectID,
				BitmaskIndex:    0,
				RequiredMask:    nil,
				ParallelMask:    nil,
				RecommendedMask: nil,
			}
		} else {
			s.logger.Error("GetEnrollmentFacts: getSubjectPrereqMaskCached FAILED",
				zap.String("subject_id", classFact.SubjectID),
				zap.Error(err),
			)
			return nil, response.NewInternalServerError(fmt.Errorf("get prerequisite masks: %w", err))
		}
	}

	// s.logger.Debug("GetEnrollmentFacts SUCCESS",
	// 	zap.String("subject_id", classFact.SubjectID),
	// 	zap.Int32("class_id", classID),
	// 	zap.String("student_id", studentID),
	// 	zap.Int("required_mask_words", len(prereqMasks.RequiredMask)),
	// 	zap.Int("parallel_mask_words", len(prereqMasks.ParallelMask)),
	// 	zap.Int("passed_mask_words", len(passedMask)),
	// 	zap.Int("registering_mask_words", len(registeringSubjectsMask)),
	// )

	return &dto.EnrollmentFactsRes{
		// Class facts
		ClassID:          classFact.ClassID,
		TheoryCapacity:   classFact.TheoryCapacity,
		PracticeCapacity: classFact.PracticeCapacity,
		SubjectID:        classFact.SubjectID,
		SubjectCredits:   int32(classFact.SubjectCredits),
		SubjectLevel:     int32(classFact.SubjectLevel),
		// Student passed subjects
		PassedSubjectsMask: passedMask,
		PassedSubjectIDs:   passedIDs,
		TotalCreditsEarned: totalCredits,
		// Subject prerequisites
		SubjectBitmaskIndex: int32(prereqMasks.BitmaskIndex),
		RequiredMask:        prereqMasks.RequiredMask,
		ParallelMask:        prereqMasks.ParallelMask,
		RecommendedMask:     prereqMasks.RecommendedMask,
		// Registering subjects mask
		RegisteringSubjectsMask: registeringSubjectsMask,
	}, nil
}

// ============================================================================
// ENROLLMENT FACTS CACHING HELPERS (Tier 1 Optimization)
// ============================================================================

// getClassFactCached retrieves ClassFact from cache or DB
// Cache Key: classfact:{class_id}
// TTL: 1 hour (class info rarely changes during registration)
func (s *sClassService) getClassFactCached(ctx context.Context, classID int32) (*entity.ClassFact, error) {
	cacheKey := cache.BuildClassFactKey(classID)

	// Try cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		// Cache hit - decode
		var cached cache.CacheableClassFact
		if err := serialization.JSON.NewDecoder(bytes.NewReader(cachedData)).Decode(&cached); err == nil {
			// s.logger.Debug("getClassFactCached CACHE HIT",
			// 	zap.Int32("class_id", classID),
			// 	zap.String("subject_id", cached.SubjectID),
			// )
			return &entity.ClassFact{
				ClassID:          cached.ClassID,
				TheoryCapacity:   cached.TheoryCapacity,
				PracticeCapacity: cached.PracticeCapacity,
				SubjectID:        cached.SubjectID,
				SubjectCredits:   cached.SubjectCredits,
				SubjectLevel:     cached.SubjectLevel,
			}, nil
		}
		// Corrupted cache entry - delete and fetch from DB
		// s.logger.Warn("Corrupted ClassFact cache, refetching", zap.Int32("class_id", classID))
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil {
		// Only log non-context-canceled errors as warnings
		if err != context.Canceled && err != context.DeadlineExceeded {
			s.logger.Warn("Redis GET error for ClassFact", zap.Error(err), zap.Int32("class_id", classID))
		}
	}

	// Cache miss - use singleflight to prevent thundering herd on same classID
	// s.logger.Debug("getClassFactCached CACHE MISS, fetching from DB via singleflight",
	// 	zap.Int32("class_id", classID),
	// )
	sfKey := fmt.Sprintf("classfact:%d", classID)
	result, err, _ := s.singleflight.Do(sfKey, func() (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in singleflight classRepo.GetClassFact", zap.Any("panic", r))
			}
		}()

		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()

		classFact, err := s.classRepo.GetClassFact(dbCtx, classID)
		if err != nil {
			s.logger.Error("getClassFactCached: GetClassFact FAILED",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			return nil, err
		}

		// s.logger.Debug("getClassFactCached: DB FETCH SUCCESS",
		// 	zap.Int32("class_id", classID),
		// 	zap.String("subject_id", classFact.SubjectID),
		// )

		// Cache async (fire-and-forget)
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			cacheModel := cache.CacheableClassFact{
				ClassID:          classFact.ClassID,
				TheoryCapacity:   classFact.TheoryCapacity,
				PracticeCapacity: classFact.PracticeCapacity,
				SubjectID:        classFact.SubjectID,
				SubjectCredits:   classFact.SubjectCredits,
				SubjectLevel:     classFact.SubjectLevel,
			}

			var buf bytes.Buffer
			if err := serialization.JSON.NewEncoder(&buf).Encode(cacheModel); err != nil {
				s.logger.Warn("Failed to encode ClassFact for cache", zap.Error(err))
				return nil
			}

			if err := s.redisClient.Set(ctxAsync, cacheKey, buf.Bytes(), cache.AddJitter(cache.ClassFactTTL)).Err(); err != nil {
				s.logger.Warn("Failed to cache ClassFact", zap.Error(err))
			}
			return nil
		})

		return classFact, nil
	})
	if err != nil {
		return nil, err
	}

	return result.(*entity.ClassFact), nil
}

// getStudentPassedMaskCached retrieves student's passed subjects from cache or DB
// Cache Key: student:passed:{student_id}
// TTL: 5 minutes (changes after grades finalized)
func (s *sClassService) getStudentPassedMaskCached(ctx context.Context, studentID string) ([]uint64, []string, float64, error) {
	cacheKey := cache.BuildStudentPassedMaskKey(studentID)

	// Try cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		// Cache hit - decode
		var cached cache.CacheableStudentPassedMask
		if err := serialization.JSON.NewDecoder(bytes.NewReader(cachedData)).Decode(&cached); err == nil {
			// s.logger.Debug("getStudentPassedMaskCached CACHE HIT",
			// 	zap.String("student_id", studentID),
			// 	zap.Int("passed_count", len(cached.PassedSubjectIDs)),
			// 	zap.Float64("total_credits", cached.TotalCreditsEarned),
			// )
			return cached.PassedSubjectsMask, cached.PassedSubjectIDs, cached.TotalCreditsEarned, nil
		}
		// Corrupted cache entry - delete and fetch from DB
		// s.logger.Warn("Corrupted StudentPassedMask cache, refetching", zap.String("student_id", studentID))
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil {
		// Only log non-context-canceled errors as warnings
		if err != context.Canceled && err != context.DeadlineExceeded {
			s.logger.Warn("Redis GET error for StudentPassedMask", zap.Error(err), zap.String("student_id", studentID))
		}
	}

	// Cache miss - use singleflight to prevent thundering herd on same studentID
	// s.logger.Debug("getStudentPassedMaskCached CACHE MISS, fetching from DB via singleflight",
	// 	zap.String("student_id", studentID),
	// )
	type studentPassedResult struct {
		mask         []uint64
		ids          []string
		totalCredits float64
	}
	sfKey := fmt.Sprintf("student-passed:%s", studentID)
	result, err, _ := s.singleflight.Do(sfKey, func() (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("panic in singleflight studentCourseTermRepo.GetStudentPassedSubjectsWithBitmaskIndex", zap.Any("panic", r))
			}
		}()

		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()

		passedSubjects, err := s.studentCourseTermRepo.GetStudentPassedSubjectsWithBitmaskIndex(dbCtx, studentID)
		if err != nil {
			s.logger.Error("getStudentPassedMaskCached: GetStudentPassedSubjectsWithBitmaskIndex FAILED",
				zap.String("student_id", studentID),
				zap.Error(err),
			)
			return nil, err
		}

		// Compute dynamic bitmask
		var passedMask bitmask.Mask
		var totalCredits float64
		passedIDs := make([]string, 0, len(passedSubjects))
		for _, subject := range passedSubjects {
			if subject.BitmaskIndex >= 0 {
				passedMask = bitmask.Set(passedMask, int(subject.BitmaskIndex))
				passedIDs = append(passedIDs, subject.SubjectID)
				totalCredits += subject.Credits
			}
		}

		// s.logger.Debug("getStudentPassedMaskCached: DB FETCH SUCCESS",
		// 	zap.String("student_id", studentID),
		// 	zap.Int("passed_count", len(passedIDs)),
		// 	zap.Float64("total_credits", totalCredits),
		// )

		// Cache async (fire-and-forget)
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			cacheModel := cache.CacheableStudentPassedMask{
				StudentID:          studentID,
				PassedSubjectsMask: passedMask,
				PassedSubjectIDs:   passedIDs,
				TotalCreditsEarned: totalCredits,
			}

			var buf bytes.Buffer
			if err := serialization.JSON.NewEncoder(&buf).Encode(cacheModel); err != nil {
				s.logger.Warn("Failed to encode StudentPassedMask for cache", zap.Error(err))
				return nil
			}

			if err := s.redisClient.Set(ctxAsync, cacheKey, buf.Bytes(), cache.AddJitter(cache.StudentPassedMaskTTL)).Err(); err != nil {
				s.logger.Warn("Failed to cache StudentPassedMask", zap.Error(err))
			}
			return nil
		})

		return &studentPassedResult{
			mask:         passedMask,
			ids:          passedIDs,
			totalCredits: totalCredits,
		}, nil
	})
	if err != nil {
		return nil, nil, 0, err
	}

	r := result.(*studentPassedResult)
	return r.mask, r.ids, r.totalCredits, nil
}

// getSubjectPrereqMaskCached retrieves subject prerequisites from cache or DB
// Cache Key: subject:prereq:{subject_id}
// TTL: 24 hours (curriculum data is static)
func (s *sClassService) getSubjectPrereqMaskCached(ctx context.Context, subjectID string) (*repo.SubjectPrerequisiteMasks, error) {
	cacheKey := cache.BuildSubjectPrereqMaskKey(subjectID)

	// Try cache first
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		// Cache hit - decode
		var cached cache.CacheableSubjectPrereqMask
		if err := serialization.JSON.NewDecoder(bytes.NewReader(cachedData)).Decode(&cached); err == nil {
			// s.logger.Debug("getSubjectPrereqMaskCached CACHE HIT",
			// 	zap.String("subject_id", subjectID),
			// 	zap.Int("required_mask_words", len(cached.RequiredMask)),
			// 	zap.Int("parallel_mask_words", len(cached.ParallelMask)),
			// )
			return &repo.SubjectPrerequisiteMasks{
				SubjectID:       cached.SubjectID,
				BitmaskIndex:    cached.BitmaskIndex,
				RequiredMask:    cached.RequiredMask,
				ParallelMask:    cached.ParallelMask,
				RecommendedMask: cached.RecommendedMask,
			}, nil
		}
		// Corrupted cache entry - delete and fetch from DB
		s.logger.Warn("Corrupted SubjectPrereqMask cache, refetching", zap.String("subject_id", subjectID))
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil && err != context.Canceled && err != context.DeadlineExceeded {
		s.logger.Warn("Redis GET error for SubjectPrereqMask", zap.Error(err), zap.String("subject_id", subjectID))
	}

	// Cache miss - fetch from DB
	// s.logger.Debug("getSubjectPrereqMaskCached CACHE MISS, fetching from DB",
	// 	zap.String("subject_id", subjectID),
	// )

	timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	prereqMasks, err := s.prerequisiteRepo.GetSubjectPrerequisiteMasks(dbCtx, subjectID)
	if err != nil {
		// Check if it's context canceled (expected when client disconnects)
		if err == context.Canceled || err == context.DeadlineExceeded {
			s.logger.Debug("getSubjectPrereqMaskCached: Context canceled/deadline exceeded",
				zap.String("subject_id", subjectID),
			)
		} else {
			s.logger.Error("getSubjectPrereqMaskCached: GetSubjectPrerequisiteMasks FAILED",
				zap.String("subject_id", subjectID),
				zap.Error(err),
			)
		}
		return nil, err
	}

	// s.logger.Debug("getSubjectPrereqMaskCached: DB FETCH SUCCESS",
	// 	zap.String("subject_id", subjectID),
	// 	zap.Int("required_mask_words", len(prereqMasks.RequiredMask)),
	// 	zap.Int("parallel_mask_words", len(prereqMasks.ParallelMask)),
	// )

	// Cache async (fire-and-forget)
	s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		cacheModel := cache.CacheableSubjectPrereqMask{
			SubjectID:       prereqMasks.SubjectID,
			BitmaskIndex:    prereqMasks.BitmaskIndex,
			RequiredMask:    prereqMasks.RequiredMask,
			ParallelMask:    prereqMasks.ParallelMask,
			RecommendedMask: prereqMasks.RecommendedMask,
		}

		var buf bytes.Buffer
		if err := serialization.JSON.NewEncoder(&buf).Encode(cacheModel); err != nil {
			s.logger.Warn("Failed to encode SubjectPrereqMask for cache", zap.Error(err))
			return nil
		}

		if err := s.redisClient.Set(ctxAsync, cacheKey, buf.Bytes(), cache.AddJitter(cache.SubjectPrereqMaskTTL)).Err(); err != nil {
			s.logger.Warn("Failed to cache SubjectPrereqMask", zap.Error(err))
		}
		return nil
	})

	return prereqMasks, nil
}

func ClassServiceImpl(
	classRepo repo.ClassRepository,
	config setting.Config,
	classDomainService service.IClassDomainService,
	scheduleRepo repo.ScheduleRepository,
	scheduleService IScheduleService,
	authClient client.IAuthClient,
	registrationClient client.IRegistrationClient,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
	studentCourseTermRepo repo.StudentCourseTermRepository,
	prerequisiteRepo repo.PrerequisiteRepository,
) IClassService {
	return &sClassService{
		classRepo:             classRepo,
		config:                config,
		classDomainService:    classDomainService,
		scheduleRepo:          scheduleRepo,
		scheduleService:       scheduleService,
		authClient:            authClient,
		registrationClient:    registrationClient,
		logger:                logger,
		redisClient:           redisClient,
		cacheExecutor:         cacheExecutor,
		studentCourseTermRepo: studentCourseTermRepo,
		prerequisiteRepo:      prerequisiteRepo,
	}
}

// ====================  CACHE HELPER FUNCTIONS ====================

// convertDTOToCacheSummary converts GetClassRes DTO to CacheableClassSummaryWithSchedules
// for caching with embedded schedules (no extra fetch needed on cache hit)
func convertDTOToCacheSummary(dto *dto.GetClassRes) *cache.CacheableClassSummaryWithSchedules {
	if dto == nil {
		return nil
	}

	// Convert schedules DTO to cache model
	cacheSchedules := make([]cache.CacheableScheduleSummary, 0, len(dto.Schedules))
	for _, sched := range dto.Schedules {
		cacheSchedules = append(cacheSchedules, cache.CacheableScheduleSummary{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
		})
	}

	return &cache.CacheableClassSummaryWithSchedules{
		ClassID:              dto.ClassID,
		SemesterID:           dto.SemesterID,
		CourseID:             dto.CourseID,
		ClassSemester:        dto.ClassSemester,
		GroupClass:           dto.GroupClass,
		RoomID:               dto.RoomID,
		Language:             dto.Language,
		TheoryLecturer:       dto.TheoryLecturer,
		PracticeLecturer:     dto.PracticeLecturer,
		PracticeRoomID:       dto.PracticeRoomID,
		TheoryCapacity:       dto.TheoryCapacity,
		PracticeCapacity:     dto.PracticeCapacity,
		TheoryInstructorID:   dto.TheoryInstructorID,
		PracticeInstructorID: dto.PracticeInstructorID,
		// CreatedAt:            dto.CreatedAt.Format(time.RFC3339),
		// UpdatedAt:            dto.UpdatedAt.Format(time.RFC3339),
		Schedules: cacheSchedules,
	}
}

// buildGetClassResFromCache converts cached model back to DTO
func buildGetClassResFromCache(cached *cache.CacheableClassSummaryWithSchedules) *dto.GetClassRes {
	if cached == nil {
		return nil
	}

	// Convert cache schedules back to DTO
	dtoSchedules := make([]dto.GetScheduleRes, 0, len(cached.Schedules))
	for _, sched := range cached.Schedules {
		dtoSchedules = append(dtoSchedules, dto.GetScheduleRes{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
			WeeksMask:    sched.WeeksMask,
		})
	}

	// Parse ISO 8601 strings back to time.Time
	// createdAt, _ := time.Parse(time.RFC3339, cached.CreatedAt)
	// updatedAt, _ := time.Parse(time.RFC3339, cached.UpdatedAt)

	return &dto.GetClassRes{
		ClassID:              cached.ClassID,
		SemesterID:           cached.SemesterID,
		CourseID:             cached.CourseID,
		ClassSemester:        cached.ClassSemester,
		GroupClass:           cached.GroupClass,
		RoomID:               cached.RoomID,
		Language:             cached.Language,
		TheoryLecturer:       cached.TheoryLecturer,
		PracticeLecturer:     cached.PracticeLecturer,
		PracticeRoomID:       cached.PracticeRoomID,
		TheoryCapacity:       cached.TheoryCapacity,
		PracticeCapacity:     cached.PracticeCapacity,
		TheoryInstructorID:   cached.TheoryInstructorID,
		PracticeInstructorID: cached.PracticeInstructorID,
		// CreatedAt:            createdAt,
		// UpdatedAt:            updatedAt,
		Schedules: dtoSchedules,
	}
}
