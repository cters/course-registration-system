package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	service "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"go.uber.org/zap"
)

type sClassService struct {
	classRepo          repo.ClassRepository
	classDomainService service.IClassDomainService
	scheduleRepo       repo.ScheduleRepository
	scheduleService    IScheduleService
	authClient         client.IAuthClient
	logger             *zap.Logger
	redisClient        *redis.Client
}

// GetClassById implements IClassService.
func (s *sClassService) GetClassById(ctx context.Context, classID int32) (output *dto.GetClassRes, err error) {
	result, err := s.classRepo.GetClassById(ctx, classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get class by id: %w", err))
	}
	if result == nil {
		return nil, response.NewAPIError(
			http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
			map[string]any{"class_id": classID},
		)
	}

	// Convert entity to DTO for HTTP response
	return &dto.GetClassRes{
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
	if err := s.classRepo.DeleteClass(ctx, classID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return response.NewInternalServerError(fmt.Errorf("delete class: %w", err))
	}

	return nil
}

// UpdateClass implements IClassService.
func (s *sClassService) UpdateClass(ctx context.Context, in *dto.UpdateClassReq) (output *dto.UpdateClassRes, err error) {
	// Set default values if not provided
	language := in.Language
	if in.Language == "" {
		language = "Vietnamese"
	}

	roomID := int32(0)
	if in.RoomID != nil {
		roomID = *in.RoomID
	}

	theoryLecturer := ""
	if in.TheoryLecturer != nil {
		theoryLecturer = *in.TheoryLecturer
	}

	practiceLecturer := ""
	if in.PracticeLecturer != nil {
		practiceLecturer = *in.PracticeLecturer
	}

	practiceRoomID := int32(0)
	if in.PracticeRoomID != nil {
		practiceRoomID = *in.PracticeRoomID
	}

	theoryCapacity := int32(50)
	if in.TheoryCapacity != nil {
		theoryCapacity = *in.TheoryCapacity
	}

	practiceCapacity := int32(30)
	if in.PracticeCapacity != nil {
		practiceCapacity = *in.PracticeCapacity
	}

	theoryInstructorID := ""
	if in.TheoryInstructorID != nil {
		theoryInstructorID = *in.TheoryInstructorID
	}

	practiceInstructorID := ""
	if in.PracticeInstructorID != nil {
		practiceInstructorID = *in.PracticeInstructorID
	}

	result, err := s.classRepo.UpdateClass(ctx, &entity.Class{
		ClassID:              in.ClassID,
		SemesterID:           in.SemesterID,
		CourseID:             in.CourseID,
		ClassSemester:        in.ClassSemester,
		GroupClass:           in.GroupClass,
		RoomID:               roomID,
		Language:             language,
		TheoryLecturer:       theoryLecturer,
		PracticeLecturer:     practiceLecturer,
		PracticeRoomID:       practiceRoomID,
		TheoryCapacity:       theoryCapacity,
		PracticeCapacity:     practiceCapacity,
		TheoryInstructorID:   theoryInstructorID,
		PracticeInstructorID: practiceInstructorID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": in.ClassID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("update class: %w", err))
	}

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
	results, err := s.classRepo.GetClassesByCourse(ctx, courseID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get classes by course: %w", err))
	}

	// Extract class IDs to fetch schedules
	classIDs := make([]int32, 0, len(results))
	for _, r := range results {
		classIDs = append(classIDs, r.ClassID)
	}

	// Get schedules for all classes
	var schedulesByClassID map[int32][]dto.GetScheduleRes
	if len(classIDs) > 0 {
		schedulesRes, err := s.scheduleService.GetSchedulesByClassIDs(ctx, classIDs)
		if err != nil {
			s.logger.Warn("Failed to get schedules for classes", zap.Error(err))
			schedulesByClassID = make(map[int32][]dto.GetScheduleRes)
		} else if schedulesRes != nil {
			// Group schedules by class ID
			schedulesByClassID = make(map[int32][]dto.GetScheduleRes)
			for _, sched := range schedulesRes.Schedules {
				schedulesByClassID[sched.ClassID] = append(schedulesByClassID[sched.ClassID], sched)
			}
		} else {
			schedulesByClassID = make(map[int32][]dto.GetScheduleRes)
		}
	} else {
		schedulesByClassID = make(map[int32][]dto.GetScheduleRes)
	}

	classes := make([]*dto.GetClassRes, 0, len(results))
	for _, r := range results {
		classes = append(classes, &dto.GetClassRes{
			ClassID:              r.ClassID,
			SemesterID:           r.SemesterID,
			CourseID:             r.CourseID,
			ClassSemester:        r.ClassSemester,
			GroupClass:           r.GroupClass,
			RoomID:               r.RoomID,
			Language:             r.Language,
			TheoryLecturer:       r.TheoryLecturer,
			PracticeLecturer:     r.PracticeLecturer,
			PracticeRoomID:       r.PracticeRoomID,
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   r.TheoryInstructorID,
			PracticeInstructorID: r.PracticeInstructorID,
			CreatedAt:            r.CreatedAt,
			UpdatedAt:            r.UpdatedAt,
			Schedules:            schedulesByClassID[r.ClassID],
		})
	}

	return classes, nil
}

// GetClassDetails implements IClassService.
func (s *sClassService) GetClassDetails(ctx context.Context, classID int32) (output *dto.ClassDetailsRes, err error) {
	// Repository now returns entity.Class with details
	result, err := s.classRepo.GetClassWithDetails(ctx, classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get class details: %w", err))
	}

	// Get instructor information from auth service
	if result.TheoryInstructorID != "" {
		if _, err := s.authClient.GetInstructorById(ctx, result.TheoryInstructorID); err != nil {
			s.logger.Warn("Failed to get theory instructor info", zap.Error(err))
		}
	}

	if result.PracticeInstructorID != "" {
		if _, err := s.authClient.GetInstructorById(ctx, result.PracticeInstructorID); err != nil {
			s.logger.Warn("Failed to get practice instructor info", zap.Error(err))
		}
	}

	// Convert entity to DTO for HTTP response
	output = &dto.ClassDetailsRes{
		ClassId:              result.ClassID,
		SubjectName:          result.SubjectName,
		SubjectId:            result.SubjectID,
		Language:             result.Language,
		GroupClass:           result.GroupClass,
		TheoryLecturer:       result.TheoryLecturer,
		PracticeLecturer:     result.PracticeLecturer,
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   result.TheoryInstructorID,
		PracticeInstructorID: result.PracticeInstructorID,
	}

	return output, nil
}

func (s *sClassService) ValidateClassAvailabilityAndGetVersion(ctx context.Context, newClassID int32, registeredClassIDs []int32, hasSchedules bool) (isAvailable bool, version int32, err error) {
	newClass, err := s.classRepo.GetClassById(ctx, newClassID)
	if err != nil {
		return false, -1, err
	}
	if newClass == nil {
		return false, -1, response.NewNotFoundError("Class not found")
	}

	if !s.classDomainService.ValidateClassHasAvailableSlot(*newClass) {
		return false, -1, response.NewValidationError("Class is full")
	}

	if hasSchedules {
		newClassSchedules, err := s.scheduleRepo.GetSchedulesByClassIDs(ctx, []int32{newClassID})
		if err != nil {
			return false, -1, response.NewNotFoundError("Failed to get new class schedule: " + err.Error())
		}

		registeredClassSchedules, err := s.scheduleRepo.GetSchedulesByClassIDs(ctx, registeredClassIDs)
		if err != nil {
			return false, -1, response.NewNotFoundError("Failed to get registered class schedules: " + err.Error())
		}

		if !s.classDomainService.ValidateNoScheduleConflict((*newClassSchedules)[0], *registeredClassSchedules) {
			return false, -1, response.NewValidationError("Schedule conflict detected")
		}
	}

	return true, newClass.Version, nil
}

func (s *sClassService) UpdateClassAddOneEnrollment(ctx context.Context, classID int32) (err error) {
	_, err = s.classRepo.UpdateClassAddOneEnrollment(ctx, classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return response.NewAPIError(
				http.StatusNotFound, response.ErrResourceNotFound, "Class not found",
				map[string]any{"class_id": classID},
			)
		}
		return response.NewInternalServerError(fmt.Errorf("update class add one enrollment: %w", err))
	}
	return nil
}

func ClassServiceImpl(
	classRepo repo.ClassRepository,
	classDomainService service.IClassDomainService,
	scheduleRepo repo.ScheduleRepository,
	scheduleService IScheduleService,
	authClient client.IAuthClient,
	logger *zap.Logger,
	redisClient *redis.Client,
) IClassService {
	return &sClassService{
		classRepo:          classRepo,
		classDomainService: classDomainService,
		scheduleRepo:       scheduleRepo,
		scheduleService:    scheduleService,
		authClient:         authClient,
		logger:             logger,
		redisClient:        redisClient,
	}
}
