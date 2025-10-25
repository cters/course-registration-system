package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
	"go.uber.org/zap"
)

type sClassService struct {
	classRepo   repo.ClassRepository
	authClient  *client.AuthClient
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
	// Set default values if not provided
	language := &in.Language
	if in.Language == "" {
		defaultLang := "Vietnamese"
		language = &defaultLang
	}
	
	theoryCapacity := int32(50)
	if in.TheoryCapacity != nil {
		theoryCapacity = *in.TheoryCapacity
	}
	
	practiceCapacity := int32(30)
	if in.PracticeCapacity != nil {
		practiceCapacity = *in.PracticeCapacity
	}

	result, err := s.classRepo.CreateClass(ctx, &entity.Class{
		SemesterID:           in.SemesterID,
		CourseID:             in.CourseID,
		ClassSemester:        in.ClassSemester,
		GroupClass:           in.GroupClass,
		RoomID:               utils.ToNullInt32(in.RoomID),
		Language:             language,
		TheoryLecturer:       utils.ToNullString(in.TheoryLecturer),
		PracticeLecturer:     utils.ToNullString(in.PracticeLecturer),
		PracticeRoomID:       utils.ToNullInt32(in.PracticeRoomID),
		TheoryCapacity:       &theoryCapacity,
		PracticeCapacity:     &practiceCapacity,
		TheoryInstructorID:   utils.ToNullString(in.TheoryInstructorID),
		PracticeInstructorID: utils.ToNullString(in.PracticeInstructorID),
	})
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to create class: %w", err)
	}

	return http.StatusCreated, &dto.CreateClassRes{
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
func (s *sClassService) DeleteClass(ctx context.Context, classID int32) (codeResult int, err error) {
	err = s.classRepo.DeleteClass(ctx, classID)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to delete class: %w", err)
	}
	return http.StatusOK, nil
}

// UpdateClass implements IClassService.
func (s *sClassService) UpdateClass(ctx context.Context, in *dto.UpdateClassReq) (codeResult int, output *dto.UpdateClassRes, err error) {
	// Set default values if not provided
	language := &in.Language
	if in.Language == "" {
		defaultLang := "Vietnamese"
		language = &defaultLang
	}
	
	theoryCapacity := int32(50)
	if in.TheoryCapacity != nil {
		theoryCapacity = *in.TheoryCapacity
	}
	
	practiceCapacity := int32(30)
	if in.PracticeCapacity != nil {
		practiceCapacity = *in.PracticeCapacity
	}

	result, err := s.classRepo.UpdateClass(ctx, &entity.Class{
		ClassID:              in.ClassID,
		SemesterID:           in.SemesterID,
		CourseID:             in.CourseID,
		ClassSemester:        in.ClassSemester,
		GroupClass:           in.GroupClass,
		RoomID:               utils.ToNullInt32(in.RoomID),
		Language:             language,
		TheoryLecturer:       utils.ToNullString(in.TheoryLecturer),
		PracticeLecturer:     utils.ToNullString(in.PracticeLecturer),
		PracticeRoomID:       utils.ToNullInt32(in.PracticeRoomID),
		TheoryCapacity:       &theoryCapacity,
		PracticeCapacity:     &practiceCapacity,
		TheoryInstructorID:   utils.ToNullString(in.TheoryInstructorID),
		PracticeInstructorID: utils.ToNullString(in.PracticeInstructorID),
	})
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to update class: %w", err)
	}

	// Return success code and updated class details
	return http.StatusOK, &dto.UpdateClassRes{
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

func (s *sClassService) GetClassesByCourse(ctx context.Context, courseID int32) (codeResult int, output []*dto.GetClassRes, err error) {
	results, err := s.classRepo.GetClassesByCourse(ctx, courseID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to get classes by course: %w", err)
	}
	fmt.Println("Results:", len(results))

	classes := make([]*dto.GetClassRes, 0, len(results))
	for _, r := range results {
		classes = append(classes, &dto.GetClassRes{
			ClassID:              r.ClassID,
			SemesterID:           r.SemesterID,
			CourseID:             r.CourseID,
			ClassSemester:        r.ClassSemester,
			GroupClass:           r.GroupClass,
			RoomID:               utils.FromNullInt32(r.RoomID),
			Language:             r.Language,
			TheoryLecturer:       utils.FromNullString(r.TheoryLecturer),
			PracticeLecturer:     utils.FromNullString(r.PracticeLecturer),
			PracticeRoomID:       utils.FromNullInt32(r.PracticeRoomID),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.FromNullString(r.TheoryInstructorID),
			PracticeInstructorID: utils.FromNullString(r.PracticeInstructorID),
			CreatedAt:            *r.CreatedAt,
			UpdatedAt:            *r.UpdatedAt,
		})
	}
	return http.StatusOK, classes, nil
}

// GetClassDetails implements IClassService.
func (s *sClassService) GetClassDetails(ctx context.Context, classID int32) (codeResult int, output *dto.ClassDetailsRes, err error) {
	result, err := s.classRepo.GetClassDetails(ctx, classID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to get class details: %w", err)
	}

	// Get instructor information from auth service
	var theoryInstructorName, practiceInstructorName string
	
	if result.TheoryInstructorID != nil {
		if instructor, err := s.authClient.GetInstructorById(ctx, *result.TheoryInstructorID); err == nil {
			theoryInstructorName = instructor.InstructorName
		} else {
			s.logger.Warn("Failed to get theory instructor info", zap.Error(err))
		}
	}
	
	if result.PracticeInstructorID != nil {
		if instructor, err := s.authClient.GetInstructorById(ctx, *result.PracticeInstructorID); err == nil {
			practiceInstructorName = instructor.InstructorName
		} else {
			s.logger.Warn("Failed to get practice instructor info", zap.Error(err))
		}
	}

	// Convert repository DTO to service DTO
	output = &dto.ClassDetailsRes{
		ClassId:              result.ClassId,
		SubjectCode:          result.SubjectCode,
		SubjectName:          result.SubjectName,
		Language:             result.Language,
		GroupClass:          result.GroupClass,
		TheoryLecturer:       &theoryInstructorName,
		PracticeGroup:        result.PracticeGroup,
		PracticeLecturer:     &practiceInstructorName,
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		CurrentEnrollment:    result.CurrentEnrollment,
		DayOfWeek:            result.DayOfWeek,
		TimeSlot:             result.TimeSlot,
		Room:                 result.Room,
		Campus:               result.Campus,
		PracticeRoom:         result.PracticeRoom,
		StudyWeek:            result.StudyWeek,
		TheoryInstructorID:   result.TheoryInstructorID,
		PracticeInstructorID: result.PracticeInstructorID,
	}

	return http.StatusOK, output, nil
}

func ClassServiceImpl(
	classRepo repo.ClassRepository,
	authClient *client.AuthClient,
	logger *zap.Logger,
	redisClient *redis.Client,
) IClassService {
	return &sClassService{
		classRepo:   classRepo,
		authClient:  authClient,
		logger:      logger,
		redisClient: redisClient,
	}
}
