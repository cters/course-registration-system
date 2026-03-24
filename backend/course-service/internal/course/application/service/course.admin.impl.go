package service

import (
	"context"
	"fmt"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/serialization"
	"time"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
)

type sCourseAdmin struct {
	courseRepo    repo.CourseRepository
	subjectRepo   repo.SubjectRepository
	config        setting.Config
	logger        *zap.Logger
	redisClient   *redis.Client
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
		courseRepo:    courseRepo,
		subjectRepo:   subjectRepo,
		config:        config,
		logger:        logger,
		redisClient:   redisClient,
		cacheExecutor: cacheExecutor,
	}
}

// Helper to delete course cache synchronously to prevent invalidation drops
func (s *sCourseAdmin) deleteCourseCache(ctx context.Context, course *entity.Course) {
	// Prepare keys using cache package builders
	idKey := cache.BuildCourseByIDKey(course.CourseID)
	subjectKey := cache.BuildCourseBySubjectSemesterKey(course.SubjectID, course.SemesterID)

	// Detach context to ensure invalidation completes even if client disconnects
	redisCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	// Pipeline for atomic deletion
	pipe := s.redisClient.Pipeline()
	pipe.Del(redisCtx, idKey)
	pipe.Del(redisCtx, subjectKey)

	if _, err := pipe.Exec(redisCtx); err != nil {
		s.logger.Error("Cache invalidation failed for course", zap.Error(err), zap.Int32("courseID", course.CourseID))
	}
}

func (s *sCourseAdmin) CreateCourse(ctx context.Context, in *httpDto.CreateCourseReq) (output *httpDto.CreateCourseRes, err error) {
	subjectFound, err := s.subjectRepo.CheckSubjectExists(ctx, in.SubjectID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("check subject exists: %w", err))
	}
	if !subjectFound {
		return nil, response.NewNotFoundError("subject")
	}

	courseFound, err := s.courseRepo.CheckCourseBySubjectIdAndSemesterId(ctx, in.SubjectID, in.SemesterID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("check course by subject/term: %w", err))
	}
	if courseFound {
		return nil, response.NewConflictError(map[string]any{
			"subject_id":  in.SubjectID,
			"semester_id": in.SemesterID,
			"reason":      "course already exists for subject & term",
		})
	}

	// Domain validation with value objects
	// semesterVO, err := valueobject.NewSemester(in.CourseSemester)
	// if err != nil {
	// 	return nil, response.NewValidationError(err.Error())
	// }

	course, err := entity.NewCourse(in.SubjectID, in.SemesterID)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	created, err := s.courseRepo.CreateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create course: %w", err))
	}

	// Async invalidate course cache after create
	s.cacheExecutor.Do(ctx, func(ctxAsync context.Context) error {
		cacheKey := cache.BuildCourseBySubjectSemesterKey(in.SubjectID, in.SemesterID)
		return s.redisClient.Del(ctxAsync, cacheKey).Err()
	})

	return &httpDto.CreateCourseRes{
		CourseID:   created.CourseID,
		SubjectID:  created.SubjectID,
		SemesterID: created.SemesterID,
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
	// semesterVO, err := valueobject.NewSemester(in.CourseSemester)
	// if err != nil {
	// 	return nil, response.NewValidationError(err.Error())
	// }

	course, err := entity.NewCourse(in.SubjectID, in.SemesterID)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	course.CourseID = in.CourseID

	updatedCourse, err := s.courseRepo.UpdateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("update course: %w", err))
	}

	// Cache invalidation sync (guaranteed execution to prevent stale data)
	// Prepare keys using cache package builders
	idKey := cache.BuildCourseByIDKey(updatedCourse.CourseID)
	newSubjectKey := cache.BuildCourseBySubjectSemesterKey(updatedCourse.SubjectID, updatedCourse.SemesterID)
	oldSubjectKey := cache.BuildCourseBySubjectSemesterKey(oldCourse.SubjectID, oldCourse.SemesterID)

	// Detach context to ensure invalidation completes even if client disconnects
	redisCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	// Pipeline for atomic deletion
	pipe := s.redisClient.Pipeline()
	pipe.Del(redisCtx, idKey)

	// Check if subject/term changed
	if updatedCourse.SubjectID != oldCourse.SubjectID || updatedCourse.SemesterID != oldCourse.SemesterID {
		// Delete old subject_term key
		pipe.Del(redisCtx, oldSubjectKey)
		// Delete new subject_term key (will be regenerated on next read)
		pipe.Del(redisCtx, newSubjectKey)
	} else {
		// Delete subject_term key (will be regenerated on next read)
		pipe.Del(redisCtx, newSubjectKey)
	}

	if _, err := pipe.Exec(redisCtx); err != nil {
		s.logger.Error("Cache deletion failed on UpdateCourse", zap.Error(err), zap.Int32("courseID", updatedCourse.CourseID))
	}

	out = &httpDto.UpdateCourseRes{
		CourseID:   updatedCourse.CourseID,
		SubjectID:  updatedCourse.SubjectID,
		SemesterID: updatedCourse.SemesterID,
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

	// Delete from cache synchronously to prevent dropped evictions
	s.deleteCourseCache(ctx, courseFound)

	return nil
}

func (s *sCourseAdmin) WarmUpSubjectRuleFacts(ctx context.Context) error {
	s.logger.Info("Starting cache warm-up for subject rule facts...")

	// 1. Fetch facts
	facts, err := s.subjectRepo.GetAllSubjectRuleFacts(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch all subject rule facts", zap.Error(err))
		return err
	}

	if len(facts) == 0 {
		s.logger.Info("No subject rule facts found to warm up.")
		return nil
	}

	// 2. Write to redis pipeline in chunks
	batchSize := 500
	var pipe redis.Pipeliner

	for i, fact := range facts {
		if i%batchSize == 0 {
			pipe = s.redisClient.Pipeline()
		}

		cacheKey := cache.BuildSubjectFactKey(fact.SubjectID)

		// Use high-performance JSON serialization
		factJSON, marshalErr := serialization.JSON.Marshal(fact)
		if marshalErr != nil {
			s.logger.Warn("Failed to marshal subject fact", zap.String("subject_id", fact.SubjectID), zap.Error(marshalErr))
			continue
		}

		pipe.Set(ctx, cacheKey, factJSON, cache.SubjectFactTTL)

		// Execute pipeline when batch is full or at the end
		if (i+1)%batchSize == 0 || i == len(facts)-1 {
			_, err = pipe.Exec(ctx)
			if err != nil {
				s.logger.Error("Failed to execute redis pipeline chunk", zap.Error(err))
				return err
			}
		}
	}

	s.logger.Info("Successfully warmed up cache for subject rule facts", zap.Int("total_facts", len(facts)))
	return nil
}
