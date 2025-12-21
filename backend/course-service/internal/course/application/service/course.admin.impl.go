package service

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
)

type sCourseAdmin struct {
	courseRepo   repo.CourseRepository
	subjectRepo  repo.SubjectRepository
	config       setting.Config
	logger       *zap.Logger
	redisClient  *redis.Client
	cacheExecutor *cache.AsyncCacheExecutor
}

func CourseAdminImpl(
	courseRepo repo.CourseRepository,
	subjectRepo repo.SubjectRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) ICourseAdmin {
	return &sCourseAdmin{
		courseRepo:   courseRepo,
		subjectRepo:  subjectRepo,
		config:       config,
		logger:       logger,
		redisClient:  redisClient,
		cacheExecutor: cacheExecutor,
	}
}


// Helper to delete course cache async
func (s *sCourseAdmin) deleteCourseCache(ctx context.Context, course *entity.Course) {
	s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		// Prepare keys using cache package builders
		idKey := cache.BuildCourseByIDKey(course.CourseID)
		subjectKey := cache.BuildCourseBySubjectTermKey(course.SubjectID, course.CourseSemester)

		// Pipeline for atomic deletion
		pipe := s.redisClient.Pipeline()
		pipe.Del(ctxAsync, idKey)
		pipe.Del(ctxAsync, subjectKey)

		if _, err := pipe.Exec(ctxAsync); err != nil {
			cache.LogCacheError(s.logger, "delete_course_cache", err)
		}
		return nil
	})
}

func (s *sCourseAdmin) CreateCourse(ctx context.Context, in *httpDto.CreateCourseReq) (output *httpDto.CreateCourseRes, err error) {
	subjectFound, err := s.subjectRepo.CheckSubjectExists(ctx, in.SubjectID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("check subject exists: %w", err))
	}
	if !subjectFound {
		return nil, response.NewNotFoundError("subject")
	}

	courseFound, err := s.courseRepo.CheckCourseBySubjectIdAndTerm(ctx, in.SubjectID, in.CourseSemester)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("check course by subject/term: %w", err))
	}
	if courseFound {
		return nil, response.NewConflictError(map[string]any{
			"subject_id": in.SubjectID,
			"term":       in.CourseSemester,
			"reason":     "course already exists for subject & term",
		})
	}

	// Domain validation with value objects
	semesterVO, err := valueobject.NewSemester(in.CourseSemester)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	course, err := entity.NewCourse(in.SubjectID, semesterVO)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	created, err := s.courseRepo.CreateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create course: %w", err))
	}

	// Async invalidate course cache after create
	s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		cacheKey := cache.BuildCourseBySubjectTermKey(in.SubjectID, in.CourseSemester)
		return s.redisClient.Del(ctxAsync, cacheKey).Err()
	})

	return &httpDto.CreateCourseRes{
		CourseID:          created.CourseID,
		SubjectID:         created.SubjectID,
		CourseSemester:    created.CourseSemester,
	}, nil
}

func (s *sCourseAdmin) UpdateCourse(ctx context.Context, in *httpDto.UpdateCourseReq) (out *httpDto.UpdateCourseRes, err error) {
	oldCourse, err := s.courseRepo.GetCourseById(ctx, in.CourseID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get course by id: %w", err))
	}
	if oldCourse == nil {
		return nil, response.NewNotFoundError("course")
	}

	// Domain validation for updated values
	semesterVO, err := valueobject.NewSemester(in.CourseSemester)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	course, err := entity.NewCourse(in.SubjectID, semesterVO)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	course.CourseID = in.CourseID

	updatedCourse, err := s.courseRepo.UpdateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("update course: %w", err))
	}

	// Cache invalidation async (non-blocking)
	s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		// Prepare keys using cache package builders
		idKey := cache.BuildCourseByIDKey(updatedCourse.CourseID)
		newSubjectKey := cache.BuildCourseBySubjectTermKey(updatedCourse.SubjectID, updatedCourse.CourseSemester)
		oldSubjectKey := cache.BuildCourseBySubjectTermKey(oldCourse.SubjectID, oldCourse.CourseSemester)

		// Pipeline for atomic deletion
		pipe := s.redisClient.Pipeline()
		pipe.Del(ctxAsync, idKey)

		// Check if subject/term changed
		if updatedCourse.SubjectID != oldCourse.SubjectID || updatedCourse.CourseSemester != oldCourse.CourseSemester {
			// Delete old subject_term key
			pipe.Del(ctxAsync, oldSubjectKey)
			// Delete new subject_term key (will be regenerated on next read)
			pipe.Del(ctxAsync, newSubjectKey)
		} else {
			// Delete subject_term key (will be regenerated on next read)
			pipe.Del(ctxAsync, newSubjectKey)
		}

		if _, err := pipe.Exec(ctxAsync); err != nil {
			cache.LogCacheError(s.logger, "update_course_cache", err)
		}
		return nil
	})

	out = &httpDto.UpdateCourseRes{
		CourseID:          updatedCourse.CourseID,
		SubjectID:         updatedCourse.SubjectID,
		CourseSemester:    updatedCourse.CourseSemester,
	}

	return out, nil
}

func (s *sCourseAdmin) DeleteCourse(ctx context.Context, courseID int32) (err error) {
	courseFound, err := s.courseRepo.GetCourseById(ctx, courseID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get course by id: %w", err))
	}
	if courseFound == nil {
		return response.NewNotFoundError("course")
	}

	// Delete from database
	err = s.courseRepo.DeleteCourse(ctx, courseID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("delete course: %w", err))
	}

	// Delete from cache async (non-blocking)
	s.deleteCourseCache(ctx, courseFound)

	return nil
}
