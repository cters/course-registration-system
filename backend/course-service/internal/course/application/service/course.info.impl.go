package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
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

// GetFullCourseInfoById implements ICourseInfo.
func (s *sCourseInfo) GetFullCourseInfoById(ctx context.Context, courseID int32) (codeResult int, out *dto.GetFullCourseInfoByIdRes, err error) {
	cacheKey := fmt.Sprintf("course:full:%d", courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == "NOT_FOUND" {
			return http.StatusNotFound, nil, nil
		}

		var courseRes dto.GetFullCourseInfoByIdRes
		if err := json.Unmarshal(cachedData, &courseRes); err == nil {
			return http.StatusOK, &courseRes, nil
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
			s.logger.Error("Failed to get full course info by ID", zap.Error(err))
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			if err := s.redisClient.Set(ctx, cacheKey, "NOT_FOUND", 1*time.Minute).Err(); err != nil {
				s.logger.Error("Failed to cache not found status", zap.Error(err))
			}
			return nil, nil // return nil để báo không tìm thấy
		}
		// Chuyển sang DTO
		out := &dto.GetFullCourseInfoByIdRes{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			CourseSemester:        course.CourseSemester,
			CourseMaxSlot:     course.CourseMaxSlot,
			CourseCurrentSlot: course.CourseCurrentSlot,
			SubjectTitle:      course.SubjectTitle,
			SubjectCredit:     course.SubjectCredit,
			SubjectNote:       course.SubjectNote,
		}
		// Cache dữ liệu
		data, err := json.Marshal(out)
		if err != nil {
			s.logger.Error("Failed to marshal full course for cache", zap.Error(err))
		} else {
			if err := s.redisClient.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
				s.logger.Error("Failed to cache full course data", zap.Error(err))
			}
		}
		return out, nil
	})
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	// Nếu result nil → không tìm thấy
	if result == nil {
		return http.StatusNotFound, nil, nil
	}
	// Ép kiểu kết quả trả về
	out, ok := result.(*dto.GetFullCourseInfoByIdRes)
	if !ok {
		s.logger.Error("Invalid type assertion for GetFullCourseInfoById result")
		return http.StatusInternalServerError, nil, fmt.Errorf("type assertion failed")
	}
	return http.StatusOK, out, nil
}

func (s *sCourseInfo) GetCourseById(ctx context.Context, courseID int32) (codeResult int, out *dto.GetCourseByIdRes, err error) {
	cacheKey := fmt.Sprintf("course:%d", courseID)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == "NOT_FOUND" {
			return http.StatusNotFound, nil, nil
		}

		var courseRes dto.GetCourseByIdRes
		if err := json.Unmarshal(cachedData, &courseRes); err == nil {
			return http.StatusOK, &courseRes, nil
		}
		s.logger.Warn("Failed to unmarshal cached course data", zap.Error(err))
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	result, err, _ := s.singleflight.Do(cacheKey, func() (interface{}, error) {
		// Truy vấn DB nếu cache miss
		course, err := s.courseRepo.GetCourseById(ctx, courseID)
		if err != nil {
			s.logger.Error("Failed to get course by ID", zap.Error(err))
			return nil, err
		}

		// Nếu không có kết quả, cache giá trị "NOT_FOUND"
		if course == nil {
			if err := s.redisClient.Set(ctx, cacheKey, "NOT_FOUND", 1*time.Minute).Err(); err != nil {
				s.logger.Error("Failed to cache not found status", zap.Error(err))
			}
			return nil, nil // return nil để báo không tìm thấy
		}

		// Chuyển sang DTO
		out := &dto.GetCourseByIdRes{
			CourseID:          course.CourseID,
			SubjectID:         course.SubjectID,
			CourseSemester:        course.CourseSemester,
			CourseMaxSlot:     course.CourseMaxSlot,
			CourseCurrentSlot: course.CourseCurrentSlot,
		}

		// Cache dữ liệu
		data, err := json.Marshal(out)
		if err != nil {
			s.logger.Error("Failed to marshal course for cache", zap.Error(err))
		} else {
			if err := s.redisClient.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
				s.logger.Error("Failed to cache course data", zap.Error(err))
			}
		}

		return out, nil
	})

	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	// Nếu result nil → không tìm thấy
	if result == nil {
		return http.StatusNotFound, nil, nil
	}

	// Ép kiểu kết quả trả về
	out, ok := result.(*dto.GetCourseByIdRes)
	if !ok {
		s.logger.Error("Invalid type assertion for GetCourseById result")
		return http.StatusInternalServerError, nil, fmt.Errorf("type assertion failed")
	}

	return http.StatusOK, out, nil
}

func (s *sCourseInfo) GetCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, term string) (codeResult int, out *dto.Courses, err error) {
	cacheKey := fmt.Sprintf("course:subject_term:%s:%s", subjectID, term)

	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == "NOT_FOUND" {
			return http.StatusNotFound, nil, nil
		}

		var cachedCourses dto.Courses
		if err := json.Unmarshal(cachedData, &cachedCourses); err == nil {
			return http.StatusOK, &cachedCourses, nil
		}
		s.logger.Warn("Failed to unmarshal cached course data", zap.Error(err))
	} else if err != redis.Nil {
		s.logger.Error("Redis error", zap.Error(err))
	}

	entityCourses, err := s.courseRepo.GetCourseBySubjectIdAndTerm(ctx, subjectID, term)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || len(entityCourses) == 0 {
			_ = s.redisClient.Set(ctx, cacheKey, "NOT_FOUND", 1*time.Minute).Err()
			return http.StatusNotFound, nil, nil
		}
		s.logger.Error("Failed to get course by subject ID and term", zap.Error(err))
		return http.StatusInternalServerError, nil, err
	}

	courses := make(dto.Courses, 0, len(entityCourses))
	for _, ec := range entityCourses {
		c := dto.Course{
			CourseID:          ec.CourseID,
			SubjectID:         ec.SubjectID,
			CourseSemester:        ec.CourseSemester,
			CourseMaxSlot:     ec.CourseMaxSlot,
			CourseCurrentSlot: ec.CourseCurrentSlot,
		}
		courses = append(courses, c)
	}

	out = &courses

	data, err := json.Marshal(out)
	if err != nil {
		s.logger.Error("Failed to marshal course for cache", zap.Error(err))
	} else {
		if err := s.redisClient.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
			s.logger.Error("Failed to cache course data", zap.Error(err))
		}
	}

	return http.StatusOK, out, nil
}

func (s *sCourseInfo) SearchSubjectsByCode(ctx context.Context, subjectCode string) (int, []*dto.Subject, error) {
	cacheKey := fmt.Sprintf("subject:search:%s", subjectCode)

	// Kiểm tra cache
	cachedData, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		if string(cachedData) == "NOT_FOUND" {
			return http.StatusNotFound, nil, nil
		}

		var subjects []*dto.Subject
		if err := json.Unmarshal(cachedData, &subjects); err == nil {
			return http.StatusOK, subjects, nil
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
			s.logger.Error("Failed to search subjects by code", zap.Error(err))
			return nil, err
		}

		var subjectDTOs []*dto.Subject
		for _, subject := range subjects {
			subjectDTOs = append(subjectDTOs, &dto.Subject{
				SubjectID:     subject.SubjectID,
				SubjectTitle:  subject.SubjectTitle,
				SubjectCredit: subject.SubjectCredit,
				SubjectNote:   subject.SubjectNote,
			})
		}

		data, err := json.Marshal(subjectDTOs)
		if err != nil {
			s.logger.Error("Failed to marshal search results for cache", zap.Error(err))
		} else {
			if err := s.redisClient.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
				s.logger.Error("Failed to cache search results", zap.Error(err))
			}
		}

		return subjectDTOs, nil
	})

	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	if result == nil {
		return http.StatusNotFound, nil, nil
	}

	subjects, ok := result.([]*dto.Subject)
	if !ok {
		s.logger.Error("Invalid type assertion for search results")
		return http.StatusInternalServerError, nil, fmt.Errorf("type assertion failed")
	}

	return http.StatusOK, subjects, nil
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
