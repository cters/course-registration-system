package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	appdto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service/dto"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type sCourseInfo struct {
	courseRepo   repo.CourseRepository
	subjectRepo  repo.SubjectRepository
	config       setting.Config
	logger       *zap.Logger
	redisClient  *redis.Client
	singleflight singleflight.Group
}

// -------- cache helpers --------

func (s *sCourseInfo) ttl() time.Duration {
	if s.config.RedisExpire > 0 {
		return time.Duration(s.config.RedisExpire) * time.Minute
	}
	return 5 * time.Minute
}

const notFoundSentinel = "NOT_FOUND"

// -------- methods --------

// GetFullCourseInfoById implements ICourseInfo.
func (s *sCourseInfo) GetFullCourseInfoById(ctx context.Context, courseID int32) (out *appdto.FullCourseInfo, err error) {
	cacheKey := fmt.Sprintf("course:full:%d", courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == notFoundSentinel {
			return nil, response.NewNotFoundError("course")
		}

		var courseRes appdto.FullCourseInfo
		if err := json.Unmarshal(cachedData, &courseRes); err == nil {
			return &courseRes, nil
		}
		s.logger.Warn("Failed to unmarshal cached full course data", zap.Error(err))
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		// Truy vấn DB nếu cache miss
		course, err := s.courseRepo.GetFullCourseInfoById(ctx, courseID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, time.Minute).Err()
				return nil, nil
			}
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, time.Minute).Err()
			return nil, nil // return nil để báo không tìm thấy
		}
		// Chuyển sang DTO
		out := &appdto.FullCourseInfo{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			CourseSemester:    course.CourseSemester,
			CourseMaxSlot:     course.CourseMaxSlot,
			CourseCurrentSlot: course.CourseCurrentSlot,
			SubjectTitle:      course.SubjectTitle,
			SubjectCredit:     course.SubjectCredit,
			SubjectNote:       course.SubjectNote,
		}
		// Cache dữ liệu
		data, err := json.Marshal(out)
		if err != nil {
			_ = s.redisClient.Set(ctx, cacheKey, data, s.ttl()).Err()
			s.logger.Error("Failed to marshal full course for cache", zap.Error(err))
		}
		return out, nil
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
		s.logger.Error("Invalid type assertion for GetFullCourseInfoById result")
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}
	return out, nil
}

func (s *sCourseInfo) GetCourseById(ctx context.Context, courseID int32) (out *appdto.Course, err error) {
	cacheKey := fmt.Sprintf("course:%d", courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == notFoundSentinel {
			return nil, response.NewNotFoundError("course")
		}

		var courseRes appdto.Course
		if err := json.Unmarshal(cachedData, &courseRes); err == nil {
			return &courseRes, nil
		}
		s.logger.Warn("Failed to unmarshal cached course data", zap.Error(err))
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		// Truy vấn DB nếu cache miss
		course, err := s.courseRepo.GetCourseById(ctx, courseID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, time.Minute).Err()
				return nil, nil
			}
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, time.Minute).Err()
			return nil, nil // return nil để báo không tìm thấy
		}

		// Chuyển sang DTO
		out := &appdto.Course{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			CourseSemester:    course.CourseSemester,
			CourseMaxSlot:     course.CourseMaxSlot,
			CourseCurrentSlot: course.CourseCurrentSlot,
		}

		// Cache dữ liệu
		data, err := json.Marshal(out)
		if err != nil {
			s.logger.Error("Failed to marshal course for cache", zap.Error(err))
			_ = s.redisClient.Set(ctx, cacheKey, data, s.ttl()).Err()
		}

		return out, nil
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

func (s *sCourseInfo) GetCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, term string) (out *appdto.Courses, err error) {
	cacheKey := fmt.Sprintf("course:subject_term:%s:%s", subjectID, term)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == notFoundSentinel {
			return nil, response.NewNotFoundError("course")
		}

		var cachedCourses appdto.Courses
		if err := json.Unmarshal(cachedData, &cachedCourses); err == nil {
			return &cachedCourses, nil
		}
		s.logger.Warn("Failed to unmarshal cached course data", zap.Error(err))
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	entityCourses, err := s.courseRepo.GetCourseBySubjectIdAndTerm(ctx, subjectID, term)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, 1*time.Minute).Err()
			return nil, response.NewNotFoundError("course")
		}
		s.logger.Error("Failed to get course by subject ID and term", zap.Error(err))
		return nil, response.NewInternalServerError(fmt.Errorf("get courses by subject/term: %w", err))
	}

	if len(entityCourses) == 0 {
		_ = s.redisClient.Set(ctx, cacheKey, notFoundSentinel, time.Minute).Err()
		return nil, response.NewNotFoundError("course")
	}

	courses := make(appdto.Courses, 0, len(entityCourses))
	for _, ec := range entityCourses {
		courses = append(courses, appdto.Course{
			CourseID:          ec.CourseID,
			SubjectID:         ec.SubjectID,
			CourseSemester:    ec.CourseSemester,
			CourseMaxSlot:     ec.CourseMaxSlot,
			CourseCurrentSlot: ec.CourseCurrentSlot,
		})
	}

	out = &courses

	data, err := json.Marshal(out)
	if err != nil {
		s.logger.Error("Failed to marshal course for cache", zap.Error(err))
		_ = s.redisClient.Set(ctx, cacheKey, data, s.ttl()).Err()
	}

	return out, nil
}

func (s *sCourseInfo) SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*appdto.Subject, error) {
	cacheKey := fmt.Sprintf("subject:search:%s", subjectCode)

	// Kiểm tra cache
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == "NOT_FOUND" {
			return nil, response.NewNotFoundError("subject")
		}

		var subjects []*appdto.Subject
		if err := json.Unmarshal(cachedData, &subjects); err == nil {
			return subjects, nil
		}
		s.logger.Warn("Failed to unmarshal cached search results", zap.Error(err))
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		subjects, err := s.subjectRepo.SearchSubjectsByCode(ctx, subjectCode)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				if err := s.redisClient.Set(ctx, cacheKey, "NOT_FOUND", 1*time.Minute).Err(); err != nil {
					s.logger.Error("Failed to cache not found status", zap.Error(err))
				}
				return nil, nil
			}
			return nil, err
		}

		out := make([]*appdto.Subject, 0, len(subjects))
		for _, sje := range subjects {
			// note := ""
			// if sje.SubjectNote.Valid && sje.SubjectNote.String != "" {
			// 	note = sje.SubjectNote.String
			// }
			out = append(out, &appdto.Subject{
				SubjectID:     sje.SubjectID,
				SubjectTitle:  sje.SubjectTitle,
				SubjectCredit: int32(sje.SubjectCredit),
				SubjectNote:   sje.SubjectNote,
			})
		}

		if len(out) == 0 {
			emptyArray := []*appdto.Subject{}
			if data, mErr := json.Marshal(emptyArray); mErr == nil {
				_ = s.redisClient.Set(ctx, cacheKey, data, s.ttl()).Err()
			}
			return emptyArray, nil
		}

		if data, mErr := json.Marshal(out); mErr == nil {
			_ = s.redisClient.Set(ctx, cacheKey, data, s.ttl()).Err()
		}
		return out, nil
	})

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("search subjects: %w", err))
	}

	// if result == nil {
	// 	return nil, response.NewNotFoundError("subject")
	// }

	out, ok := result.([]*appdto.Subject)
	if !ok {
		s.logger.Error("Invalid type assertion for search results")
		return nil, response.NewInternalServerError(errors.New("type assertion failed"))
	}

	return out, nil
}

func CourseInfoImpl(
	courseRepo repo.CourseRepository,
	subjectRepo repo.SubjectRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) ICourseInfo {
	return &sCourseInfo{
		courseRepo:  courseRepo,
		subjectRepo: subjectRepo,
		config:      config,
		logger:      logger,
		redisClient: redisClient,
	}
}
