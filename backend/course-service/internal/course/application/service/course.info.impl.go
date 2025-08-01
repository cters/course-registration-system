package service

import (
	"context"
	"net/http"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"go.uber.org/zap"
)

type sCourseInfo struct {
	courseRepo  repo.CourseRepository
	subjectRepo repo.SubjectRepository
	config      setting.Config
	logger      *zap.Logger
	redisClient *redis.Client
}

// GetCourseById implements ICourseInfo.
func (s *sCourseInfo) GetCourseById(ctx context.Context, courseID int32) (codeResult int, out *dto.GetCourseByIdRes, err error) {
	course, err := s.courseRepo.GetCourseById(ctx, courseID)
	if err != nil {
		s.logger.Error("Failed to get course by ID", zap.Error(err))
		return http.StatusInternalServerError, nil, err
	}

	out = &dto.GetCourseByIdRes{
		CourseID:   course.CourseID,
		SubjectID: course.SubjectID,
		CourseTerm:       course.CourseTerm,
		CourseMaxSlot: course.CourseMaxSlot,
		CourseCurrentSlot: course.CourseCurrentSlot,
	}

	return http.StatusOK, out, nil
}


// GetCourseBySubjectIdAndTerm implements ICourseInfo.
func (s *sCourseInfo) GetCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, term string) (codeResult int, out *dto.Course, err error) {
	course, err := s.courseRepo.GetCourseBySubjectIdAndTerm(ctx, subjectID, term)
	if err != nil {
		s.logger.Error("Failed to get course by subject ID and term", zap.Error(err))
		return http.StatusInternalServerError, nil, err
	}

	out = &dto.Course{
		CourseID:   course[0].CourseID,
		SubjectID:  course[0].SubjectID,
		CourseTerm: course[0].CourseTerm,
		CourseMaxSlot: course[0].CourseMaxSlot,
		CourseCurrentSlot: course[0].CourseCurrentSlot,
	}

	return http.StatusOK, out, nil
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
