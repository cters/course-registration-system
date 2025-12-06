package service

import (
	"context"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
	"go.uber.org/zap"
)

type sScheduleService struct {
	scheduleRepo       repo.ScheduleRepository
	registrationClient client.IRegistrationClient
	logger             *zap.Logger
	redisClient        *redis.Client
}

// GetSchedulesBySemesterID implements [IScheduleService].
func (s *sScheduleService) GetSchedulesByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) (output *dto.GetSchedulesRes, err error) {
	req := &registration.GetClassIDsByPeriodIDRequest{
		StudentID: studentID,
		PeriodID:  periodID,
	}

	resp, err := s.registrationClient.GetClassIDsByPeriodID(ctx, req)
	if err != nil {
		s.logger.Error("Failed to get class IDs by period ID", zap.Error(err))
		return nil, err
	}

	classIDs := make([]int32, 0, len(resp.ClassIDs))
	for _, id := range resp.ClassIDs {
		classIDs = append(classIDs, id)
	}

	result, err := s.scheduleRepo.GetSchedulesByClassIDs(ctx, classIDs)
	if err != nil {
		s.logger.Error("Failed to get schedules by class IDs", zap.Error(err))
		return nil, err
	}

	output = &dto.GetSchedulesRes{
		Schedules: make([]dto.GetScheduleRes, 0, len(*result)),
	}
	for _, sched := range *result {
		output.Schedules = append(output.Schedules, dto.GetScheduleRes{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
		})
	}
	return output, nil
}

// GetScheduleByClassIDs implements [IScheduleService].
func (s *sScheduleService) GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) (output *dto.GetSchedulesRes, err error) {
	result, err := s.scheduleRepo.GetSchedulesByClassIDs(ctx, classIDs)
	if err != nil {
		s.logger.Error("Failed to get schedules by class IDs", zap.Error(err))
		return nil, err
	}

	if result == nil {
		empty := make([]entity.Schedule, 0)
		result = &empty
	}	

	output = &dto.GetSchedulesRes{
		Schedules: make([]dto.GetScheduleRes, 0, len(*result)),
	}
	for _, sched := range *result {
		output.Schedules = append(output.Schedules, dto.GetScheduleRes{
			ScheduleID:   sched.ScheduleID,
			ClassID:      sched.ClassID,
			SubjectID:    sched.SubjectID,
			SubjectTitle: sched.SubjectTitle,
			ClassGroup:   sched.ClassGroup,
			DayOfWeek:    sched.DayOfWeek,
			PeriodStart:  sched.PeriodStart,
			PeriodEnd:    sched.PeriodEnd,
			RoomID:       sched.RoomID,
			RoomName:     sched.RoomName,
			RoomBuilding: sched.RoomBuilding,
			Campus:       sched.Campus,
			Weeks:        sched.Weeks,
		})
	}
	return output, nil
}

func ScheduleServiceImpl(
	scheduleRepo repo.ScheduleRepository,
	registrationClient client.IRegistrationClient,
	logger *zap.Logger,
	redisClient *redis.Client,
) IScheduleService {
	return &sScheduleService{
		scheduleRepo:       scheduleRepo,
		registrationClient: registrationClient,
		logger:             logger,
		redisClient:        redisClient,
	}
}
