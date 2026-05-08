package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	appdto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service/dto"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/serialization"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type sCourseInfo struct {
	courseRepo    repo.CourseRepository
	subjectRepo   repo.SubjectRepository
	config        setting.Config
	logger        *zap.Logger
	redisClient   *redis.Client
	singleflight  singleflight.Group
	cacheExecutor *cache.AsyncCacheExecutor
	searchCache   *cache.SearchSubjectCache
}

// -------- cache helpers --------
// Pre-allocate sentinel bytes to avoid string conversion on every cache comparison
var notFoundSentinelBytes = []byte(cache.NotFoundSentinel)

// -------- methods --------

// GetFullCourseInfoById implements ICourseInfo.
func (s *sCourseInfo) GetFullCourseInfoById(ctx context.Context, courseID int32) (out *appdto.FullCourseInfo, err error) {
	cacheKey := cache.BuildFullCourseInfoKey(courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if bytes.Equal(cachedData, notFoundSentinelBytes) {
			return nil, response.NewNotFoundError("course")
		}

		// PERF: Use jsoniter decoder with bytes reader (faster than Unmarshal)
		var cacheModel cache.CacheableFullCourseInfo
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		if decodeErr := decoder.Decode(&cacheModel); decodeErr == nil {
			return cache.MapCacheModelToFullCourseInfo(&cacheModel), nil
		}
		s.logger.Warn("Failed to unmarshal cached full course data")
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		// Truy vấn DB nếu cache miss
		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()
		course, err := s.courseRepo.GetFullCourseInfoById(dbCtx, courseID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
					_ = s.redisClient.Set(ctxAsync, cacheKey, notFoundSentinelBytes, cache.NotFoundTTL).Err()
					return nil
				})
				return nil, nil
			}
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
				_ = s.redisClient.Set(ctxAsync, cacheKey, notFoundSentinelBytes, cache.NotFoundTTL).Err()
				return nil
			})
			return nil, nil // return nil để báo không tìm thấy
		}

		// Convert to DTO first
		courseDTO := &appdto.FullCourseInfo{
			CourseID:                              course.CourseID,
			SubjectID:                             course.SubjectID,
			SemesterID:                            course.SemesterID,
			SubjectTitle:                          course.SubjectTitle,
			SubjectCredit:                         course.SubjectCredit,
			SubjectGraduationType:                 course.SubjectGraduationType,
			SubjectRequiredAccumulatedCreditRatio: course.SubjectRequiredAccumulatedCreditRatio,
			SubjectForeignLanguageRequired:        course.SubjectForeignLanguageRequired,
			SubjectNote:                           course.SubjectNote,
			SubjectLevel:                          course.SubjectLevel,
		}

		// Convert to cache model (denormalized for single Redis hit)
		cacheModel := cache.MapFullCourseInfoToCacheModel(courseDTO)

		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)

		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheModel); err != nil {
			s.logger.Error("Failed to marshal full course for cache", zap.Error(err))
			return course, nil
		}

		// PERF: Copy buffer data before async write (bytes.Buffer can be reused after release)
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		// PERF: Use async executor to avoid blocking on cache write
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.CouresDetailTTL).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_full_course", err)
			}
			return nil
		})
		return courseDTO, nil
	})
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get full course: %w", err))

	}
	// Nếu result nil → không tìm thấy
	if result == nil {
		return nil, response.NewNotFoundError("course")
	}

	// Ép kiểu kết quả trả về
	out, ok := result.(*appdto.FullCourseInfo)
	if !ok {
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}
	return out, nil
}

func (s *sCourseInfo) GetCourseById(ctx context.Context, courseID int32) (out *appdto.Course, err error) {
	cacheKey := cache.BuildCourseByIDKey(courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if bytes.Equal(cachedData, notFoundSentinelBytes) {
			return nil, response.NewNotFoundError("course")
		}

		// PERF: Use jsoniter decoder with bytes reader (faster than Unmarshal)
		var cacheModel cache.CacheableCourseSummary
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		if decodeErr := decoder.Decode(&cacheModel); decodeErr == nil {
			return cache.MapCacheSummaryToCourse(&cacheModel), nil
		}
		s.logger.Warn("Failed to unmarshal cached course data")
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		// Truy vấn DB nếu cache miss
		timeout := time.Duration(s.config.DBQueryTimeout) * time.Second
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()
		course, err := s.courseRepo.GetCourseById(dbCtx, courseID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
					_ = s.redisClient.Set(ctxAsync, cacheKey, notFoundSentinelBytes, cache.NotFoundTTL).Err()
					return nil
				})
				return nil, nil
			}
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
				_ = s.redisClient.Set(ctxAsync, cacheKey, notFoundSentinelBytes, cache.NotFoundTTL).Err()
				return nil
			})
			return nil, nil // return nil để báo không tìm thấy
		}

		// Convert to DTO
		courseDTO := &appdto.Course{
			CourseID:   course.CourseID,
			SubjectID:  course.SubjectID,
			SemesterID: course.SemesterID,
		}

		// Convert to cache model (lightweight summary with subject title)
		cacheModel := cache.MapCourseToCacheSummary(courseDTO, "")

		// PERF: Use buffer pool to reduce allocation pressure
		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)

		// PERF: jsoniter Marshal with buffer (2-3x faster than encoding/json)
		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheModel); err != nil {
			s.logger.Error("Failed to marshal course for cache", zap.Error(err))
			return course, nil
		}

		// PERF: Copy buffer data before async write (bytes.Buffer can be reused after release)
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		// Use buffer bytes for caching with course list TTL - async to reduce tail latency
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.CourseListTTL).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_course", err)
			}
			return nil
		})

		return courseDTO, nil
	})

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get course by id: %w", err))
	}

	// Nếu result nil → không tìm thấy
	if result == nil {
		return nil, response.NewNotFoundError("course")
	}

	// Ép kiểu kết quả trả về
	out, ok := result.(*appdto.Course)
	if !ok {
		s.logger.Error("Invalid type assertion for GetCourseById result")
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}

	return out, nil
}

func (s *sCourseInfo) GetCourseBySubjectIdAndSemesterId(ctx context.Context, subjectID string, semesterID int32) (out *appdto.SearchCoursesBySubjectCodeAppDTOs, err error) {
	cacheKey := cache.BuildCourseBySubjectSemesterKey(subjectID, semesterID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if bytes.Equal(cachedData, notFoundSentinelBytes) {
			return nil, response.NewNotFoundError("course")
		}

		// PERF: Use jsoniter decoder with bytes reader (faster than Unmarshal)
		var cacheModels []cache.CacheableSearchCourse
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		if decodeErr := decoder.Decode(&cacheModels); decodeErr == nil {
			courses := make(appdto.SearchCoursesBySubjectCodeAppDTOs, len(cacheModels))
			for i, model := range cacheModels {
				courses[i] = *cache.MapCacheSearchCourseToDTO(&model)
			}
			return &courses, nil
		}
		s.logger.Warn("Failed to unmarshal cached course data")
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	// PERF: Use singleflight to prevent cache stampede on concurrent cache misses
	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		entityCourses, err := s.courseRepo.GetCourseBySubjectIdAndSemesterId(ctx, subjectID, semesterID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinelBytes, 1*time.Minute).Err()
				return nil, nil
			}
			return nil, err
		}

		if len(entityCourses) == 0 {
			s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
				_ = s.redisClient.Set(ctxAsync, cacheKey, notFoundSentinelBytes, cache.NotFoundTTL).Err()
				return nil
			})
			return nil, nil
		}

		// Convert to cache models (lightweight summaries)
		cacheModels := make([]cache.CacheableSearchCourse, 0, len(entityCourses))
		for _, ec := range entityCourses {
			cacheModels = append(cacheModels, *cache.MapSearchCourseToCacheSummary(&appdto.SearchCoursesBySubjectCodeAppDTO{
				CourseID:      ec.CourseID,
				SubjectID:     ec.SubjectID,
				SemesterID:    ec.SemesterID,
				SubjectTitle:  ec.SubjectTitle,
				SubjectCredit: ec.SubjectCredit,
			}))
		}

		courses := make(appdto.SearchCoursesBySubjectCodeAppDTOs, 0, len(entityCourses))
		for _, ec := range entityCourses {
			courses = append(courses, appdto.SearchCoursesBySubjectCodeAppDTO{
				CourseID:      ec.CourseID,
				SubjectID:     ec.SubjectID,
				SemesterID:    ec.SemesterID,
				SubjectTitle:  ec.SubjectTitle,
				SubjectCredit: ec.SubjectCredit,
			})
		}

		out := &courses

		// PERF: Use buffer pool to reduce allocation pressure
		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)

		// PERF: jsoniter Marshal with buffer (2-3x faster than encoding/json)
		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheModels); err != nil {
			s.logger.Error("Failed to marshal course for cache", zap.Error(err))
			return out, nil
		}

		// PERF: Copy buffer data before async write (bytes.Buffer can be reused after release)
		cachedBytes := make([]byte, buf.Len())
		copy(cachedBytes, buf.Bytes())

		// Use buffer bytes for caching with course list TTL - async to reduce tail latency
		s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
			if err := s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.CourseListTTL).Err(); err != nil {
				cache.LogCacheError(s.logger, "set_courses_by_subject_semester", err)
			}
			return nil
		})

		return out, nil
	})

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get courses by subject/term: %w", err))
	}

	// Nếu result nil → không tìm thấy
	if result == nil {
		return nil, response.NewNotFoundError("course")
	}

	// Ép kiểu kết quả trả về
	out, ok := result.(*appdto.SearchCoursesBySubjectCodeAppDTOs)
	if !ok {
		s.logger.Error("Invalid type assertion for GetCourseBySubjectIdAndTerm result")
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}

	return out, nil
}

func (s *sCourseInfo) SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*appdto.Subject, error) {
	// Fast path: in-memory trigram index — zero Redis/DB overhead khi đã warm up.
	if s.searchCache.IsReady() {
		hits := s.searchCache.Search(subjectCode, 50)
		out := make([]*appdto.Subject, len(hits))
		for i, h := range hits {
			out[i] = &appdto.Subject{
				SubjectID:     h.SubjectID,
				SubjectTitle:  h.SubjectTitle,
				SubjectCredit: int32(h.SubjectCredit),
			}
		}
		return out, nil
	}

	// Slow path: Redis → DB (chỉ dùng trong thời gian khởi động trước khi cache ready).
	cacheKey := cache.BuildSubjectSearchKey(subjectCode)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if bytes.Equal(cachedData, notFoundSentinelBytes) {
			return nil, response.NewNotFoundError("subject")
		}

		// PERF: Use jsoniter decoder with bytes reader (faster than Unmarshal)
		var cacheModels []cache.CacheableSubjectSummary
		decoder := serialization.JSON.NewDecoder(bytes.NewReader(cachedData))
		if decodeErr := decoder.Decode(&cacheModels); decodeErr == nil {
			subjects := make([]*appdto.Subject, len(cacheModels))
			for i, model := range cacheModels {
				subjects[i] = cache.MapCacheSummaryToSubject(&model)
			}
			return subjects, nil
		}
		s.logger.Warn("Failed to unmarshal cached search results")
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		subjects, err := s.subjectRepo.SearchSubjectsByCode(ctx, subjectCode)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				if err := s.redisClient.Set(ctx, cacheKey, notFoundSentinelBytes, 1*time.Minute).Err(); err != nil {
					s.logger.Error("Failed to cache not found status", zap.Error(err))
				}
				return nil, nil
			}
			return nil, err
		}

		out := make([]*appdto.Subject, 0, len(subjects))
		for _, sje := range subjects {
			out = append(out, &appdto.Subject{
				SubjectID:     sje.SubjectID,
				SubjectTitle:  sje.SubjectTitle,
				SubjectCredit: int32(sje.SubjectCredit),
				SubjectNote:   sje.SubjectNote,
			})
		}

		if len(out) == 0 {
			emptyArray := []cache.CacheableSubjectSummary{}
			buf := cache.AcquireBuffer()
			defer cache.ReleaseBuffer(buf)
			encoder := serialization.JSON.NewEncoder(buf)
			if err := encoder.Encode(emptyArray); err == nil {
				cachedBytes := make([]byte, buf.Len())
				copy(cachedBytes, buf.Bytes())
				s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
					return s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.SubjectSearchTTL).Err()
				})
			}
			return out, nil
		}

		cacheModels := make([]cache.CacheableSubjectSummary, len(out))
		for i, subject := range out {
			cacheModels[i] = *cache.MapSubjectToCacheSummary(subject)
		}

		buf := cache.AcquireBuffer()
		defer cache.ReleaseBuffer(buf)
		encoder := serialization.JSON.NewEncoder(buf)
		if err := encoder.Encode(cacheModels); err == nil {
			cachedBytes := make([]byte, buf.Len())
			copy(cachedBytes, buf.Bytes())
			s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
				return s.redisClient.Set(ctxAsync, cacheKey, cachedBytes, cache.SubjectSearchTTL).Err()
			})
		}
		return out, nil
	})

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("search subjects: %w", err))
	}

	out, ok := result.([]*appdto.Subject)
	if !ok {
		s.logger.Error("Invalid type assertion for search results")
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}

	return out, nil
}

func CourseInfoImpl(
	courseRepo repo.CourseRepository,
	cacheExecutor *cache.AsyncCacheExecutor,
	subjectRepo repo.SubjectRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
	searchCache *cache.SearchSubjectCache,
) ICourseInfo {
	return &sCourseInfo{
		courseRepo:    courseRepo,
		subjectRepo:   subjectRepo,
		config:        config,
		logger:        logger,
		redisClient:   redisClient,
		cacheExecutor: cacheExecutor,
		searchCache:   searchCache,
	}
}
