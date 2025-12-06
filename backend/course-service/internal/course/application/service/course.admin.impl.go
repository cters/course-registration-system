package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/valueobject"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
)

type sCourseAdmin struct {
	courseRepo  repo.CourseRepository
	subjectRepo repo.SubjectRepository
	config      setting.Config
	logger      *zap.Logger
	redisClient *redis.Client
}

func CourseAdminImpl(
	courseRepo repo.CourseRepository,
	subjectRepo repo.SubjectRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) ICourseAdmin {
	return &sCourseAdmin{
		courseRepo:  courseRepo,
		subjectRepo: subjectRepo,
		config:      config,
		logger:      logger,
		redisClient: redisClient,
	}
}

// Helper to generate cache keys
func courseIDKey(courseID int32) string {
	return fmt.Sprintf("course:id:%d", courseID)
}

func courseSubjectTermKey(subjectID, term string) string {
	return fmt.Sprintf("course:subject_term:%s:%s", subjectID, term)
}

// Helper to delete course cache
func (s *sCourseAdmin) deleteCourseCache(ctx context.Context, course *entity.Course) {
	// Create background context with timeout
	bgCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	// Prepare keys
	idKey := courseIDKey(course.CourseID)
	subjectKey := courseSubjectTermKey(course.SubjectID, course.CourseSemester)

	// Pipeline for atomic deletion
	pipe := s.redisClient.TxPipeline()
	pipe.Del(bgCtx, idKey)
	pipe.Del(bgCtx, subjectKey)

	if _, err := pipe.Exec(bgCtx); err != nil {
		log.Printf("Failed to delete course cache: %v", err)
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
	capacityVO, err := valueobject.NewCapacity(in.CourseMaxSlot, in.CourseCurrentSlot)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	course, err := entity.NewCourse(in.SubjectID, semesterVO, capacityVO)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	created, err := s.courseRepo.CreateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create course: %w", err))
	}

	cacheKey := fmt.Sprintf("course:subject_term:%s:%s", in.SubjectID, in.CourseSemester)
	if err := s.redisClient.Del(ctx, cacheKey).Err(); err != nil {
		s.logger.Warn("Failed to delete cache after course creation", zap.String("cacheKey", cacheKey), zap.Error(err))
	}

	return &httpDto.CreateCourseRes{
		CourseID:          created.CourseID,
		SubjectID:         created.SubjectID,
		CourseSemester:    created.CourseSemester,
		CourseMaxSlot:     created.CourseMaxSlot,
		CourseCurrentSlot: created.CourseCurrentSlot,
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
	capacityVO, err := valueobject.NewCapacity(in.CourseMaxSlot, in.CourseCurrentSlot)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	course, err := entity.NewCourse(in.SubjectID, semesterVO, capacityVO)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	course.CourseID = in.CourseID

	updatedCourse, err := s.courseRepo.UpdateCourse(ctx, course)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("update course: %w", err))
	}

	// Cache invalidation and update
	go func(newCourse *entity.Course, oldSubjectID, oldTerm string) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		ttl := 5 * time.Minute
		if s.config.RedisExpire > 0 {
			ttl = time.Duration(s.config.RedisExpire) * time.Minute
		}

		// Prepare keys
		idKey := courseIDKey(newCourse.CourseID)
		newSubjectKey := courseSubjectTermKey(newCourse.SubjectID, newCourse.CourseSemester)
		oldSubjectKey := courseSubjectTermKey(oldSubjectID, oldTerm)

		// Course data
		courseMap := map[string]interface{}{
			"course_id":           newCourse.CourseID,
			"subject_id":          newCourse.SubjectID,
			"course_semester":     newCourse.CourseSemester,
			"course_max_slot":     newCourse.CourseMaxSlot,
			"course_current_slot": newCourse.CourseCurrentSlot,
		}

		pipe := s.redisClient.TxPipeline()

		// Always update ID-based key
		pipe.HSet(bgCtx, idKey, courseMap)
		pipe.Expire(bgCtx, idKey, ttl)

		// Check if subject/term changed
		if newCourse.SubjectID != oldSubjectID || newCourse.CourseSemester != oldTerm {
			// Delete old subject_term key
			pipe.Del(bgCtx, oldSubjectKey)
			// Create new subject_term key
			pipe.HSet(bgCtx, newSubjectKey, courseMap)
			pipe.Expire(bgCtx, newSubjectKey, ttl)
		} else {
			// Update existing subject_term key
			pipe.HSet(bgCtx, newSubjectKey, courseMap)
			pipe.Expire(bgCtx, newSubjectKey, ttl)
		}

		if _, err := pipe.Exec(bgCtx); err != nil {
			log.Printf("Failed to update course cache: %v", err)
		}

	}(updatedCourse, oldCourse.SubjectID, oldCourse.CourseSemester)

	out = &httpDto.UpdateCourseRes{
		CourseID:          updatedCourse.CourseID,
		SubjectID:         updatedCourse.SubjectID,
		CourseSemester:    updatedCourse.CourseSemester,
		CourseMaxSlot:     updatedCourse.CourseMaxSlot,
		CourseCurrentSlot: updatedCourse.CourseCurrentSlot,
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

	// Delete from cache async
	go func(c *entity.Course) {
		s.deleteCourseCache(context.Background(), c)
	}(courseFound)

	return nil
}
