package registration

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type GetDetailedRegisteredClassesUsecase struct {
	logger       *zap.Logger
	regisRepo    repository.RegistrationRepository
	periodRepo   repository.RegistrationPeriodRepository
	courseClient course.CourseServiceClient
}

func NewGetDetailedRegisteredClassesUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
	periodRepo repository.RegistrationPeriodRepository,
	courseClient course.CourseServiceClient,
) *GetDetailedRegisteredClassesUsecase {
	return &GetDetailedRegisteredClassesUsecase{
		regisRepo:    regisRepo,
		logger:       logger,
		periodRepo:   periodRepo,
		courseClient: courseClient,
	}
}

func (r *GetDetailedRegisteredClassesUsecase) Execute(ctx context.Context, studentID string, periodID int32) ([]*dto.DetailedClassInfo, error) {
	registrations, err := r.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student/period: %w", err))
	}
	if len(registrations) == 0 {
		return []*dto.DetailedClassInfo{}, nil
	}

	periodDetail, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if periodDetail == nil {
		return nil, response.NewNotFoundError("registration period")
	}

	// Extract class IDs to fetch schedules and enrollment counts
	classIDs := make([]int32, 0, len(registrations))
	for _, reg := range registrations {
		classIDs = append(classIDs, reg.ClassID)
	}

	// Get enrollment counts from registration repository (database)
	enrollmentCountsByClassID := make(map[int32]int32)
	counts, err := r.regisRepo.CountByClasses(ctx, classIDs)
	if err != nil {
		r.logger.Warn("CountByClasses failed", zap.Error(err))
	} else {
		enrollmentCountsByClassID = counts
	}

	classDetailsMap := make(map[int32]*course.Class)
	if r.courseClient != nil {
		qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		resp, err := r.courseClient.GetClassesByIds(qctx, &course.GetClassesByIdsRequest{
			ClassIds: classIDs,
		})
		if err != nil {
			r.logger.Warn("course.GetClassesByIds failed", zap.Error(err))
		} else if resp != nil {
			for _, cls := range resp.Classes {
				classDetailsMap[cls.ClassId] = cls
			}
		}
	}

	out := make([]*dto.DetailedClassInfo, 0, len(registrations))

	for _, reg := range registrations {
		item := &dto.DetailedClassInfo{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			CourseID:           reg.CourseID,
			GroupClass:         reg.GroupClass,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),

			// Period info
			PeriodID:          periodDetail.PeriodID,
			SemesterID:        periodDetail.SemesterID,
			PeriodName:        periodDetail.PeriodName,
			PeriodDescription: periodDetail.PeriodDescription,
			StartDate:         periodDetail.StartDate,
			EndDate:           periodDetail.EndDate,
			IsActive:          periodDetail.IsActive,

			CurrentEnrollment: enrollmentCountsByClassID[reg.ClassID],
		}

		if cls, exists := classDetailsMap[reg.ClassID]; exists {
				item.SubjectCode = cls.SubjectId
				item.SubjectName = cls.SubjectName
				item.Language = cls.Language
				if cls.GroupClass != "" {
					item.GroupClass = cls.GroupClass
				}
				item.TheoryLecturer = cls.TheoryLecturer
				item.PracticeLecturer = cls.PracticeLecturer
				item.TheoryCapacity = cls.TheoryCapacity
				item.PracticeCapacity = cls.PracticeCapacity

				if len(cls.Schedules) > 0 {
					schedules := make([]dto.ScheduleInfo, 0, len(cls.Schedules))
					for _, sched := range cls.Schedules {
						weeks := ""
						if sched.GetScheduleWeeks() != nil {
							weeks = sched.GetScheduleWeeks().GetWeeksString()
						}
						schedules = append(schedules, dto.ScheduleInfo{
							ScheduleID:   sched.ScheduleID,
							DayOfWeek:    int16(sched.DayOfWeek),
							PeriodStart:  int16(sched.PeriodStart),
							PeriodEnd:    int16(sched.PeriodEnd),
							RoomID:       sched.RoomID,
							RoomName:     sched.RoomName,
							RoomBuilding: sched.RoomBuilding,
							Campus:       sched.Campus,
							Weeks:        weeks,
						})
					}
					item.Schedules = schedules
				}
			}

		out = append(out, item)
	}

	return out, nil
}