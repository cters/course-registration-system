package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
	"go.uber.org/zap"
)

type sClassService struct {
	classRepo   repo.ClassRepository
	config      setting.Config
	logger      *zap.Logger
	redisClient *redis.Client
}

// GetClassById implements IClassService.
func (s *sClassService) GetClassById(ctx context.Context, classID int32) (codeResult int, output *dto.GetClassRes, err error) {
	result, err := s.classRepo.GetClassById(ctx, classID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to get class by id: %w", err)
	}
	return http.StatusOK, result, nil
}

// CreateClass implements IClassService.
func (s *sClassService) CreateClass(ctx context.Context, in *dto.CreateClassReq) (codeResult int, output *dto.CreateClassRes, err error) {
	result, err := s.classRepo.CreateClass(ctx, &entity.Class{
		SemesterID:    in.SemesterID,
		CourseID:      in.CourseID,
		ClassSemester: in.ClassSemester,
		GroupClass:    in.GroupClass,
		InstructorID:  utils.ToNullInt64(in.InstructorID),
		RoomID:        utils.ToNullInt32(in.RoomID),
	})
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to create class: %w", err)
	}

	return http.StatusCreated, &dto.CreateClassRes{
		ClassID:       result.ClassID,
		SemesterID:    result.SemesterID,
		CourseID:      result.CourseID,
		ClassSemester: result.ClassSemester,
		GroupClass:    result.GroupClass,
		InstructorID:  result.InstructorID,
		RoomID:        result.RoomID,
		CreatedAt:     result.CreatedAt,
		UpdatedAt:     result.UpdatedAt,
	}, nil
}

// DeleteClass implements IClassService.
func (s *sClassService) DeleteClass(ctx context.Context, classID int32) (codeResult int, err error) {
	err = s.classRepo.DeleteClass(ctx, classID)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to delete class: %w", err)
	}
	return http.StatusOK, nil
}

// UpdateClass implements IClassService.
func (s *sClassService) UpdateClass(ctx context.Context, in *dto.UpdateClassReq) (codeResult int, output *dto.UpdateClassRes, err error) {
	result, err := s.classRepo.UpdateClass(ctx, &entity.Class{
		ClassID:       in.ClassID,
		SemesterID:    in.SemesterID,
		CourseID:      in.CourseID,
		ClassSemester: in.ClassSemester,
		GroupClass:    in.GroupClass,
		InstructorID:  utils.ToNullInt64(in.InstructorID),
		RoomID:        utils.ToNullInt32(in.RoomID),
	})
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to update class: %w", err)
	}

	// Return success code and updated class details
	return http.StatusOK, result, nil
}

func (s *sClassService) GetClassesByCourse(ctx context.Context, courseID int32) (codeResult int, output []*dto.GetClassRes, err error) {
	results, err := s.classRepo.GetClassesByCourse(ctx, courseID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to get classes by course: %w", err)
	}
	fmt.Println("Results:", len(results))

	classes := make([]*dto.GetClassRes, 0, len(results))
	for _, r := range results {
		classes = append(classes, &dto.GetClassRes{
			ClassID:       r.ClassID,
			SemesterID:    r.SemesterID,
			CourseID:      r.CourseID,
			ClassSemester: r.ClassSemester,
			GroupClass:    r.GroupClass,
			InstructorID:  utils.NullInt64ToPtr(r.InstructorID),
			RoomID:        utils.NullInt32ToPtr(r.RoomID),
		})
	}
	return http.StatusOK, classes, nil
}

func ClassServiceImpl(
	classRepo repo.ClassRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) IClassService {
	return &sClassService{
		classRepo:   classRepo,
		config:      config,
		logger:      logger,
		redisClient: redisClient,
	}
}
