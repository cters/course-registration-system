package period

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type CreateRegistrationPeriodUsecase struct {
	periodRepo   repository.RegistrationPeriodRepository
	semesterRepo repository.SemesterRepository
	cacheService service.CacheService
	logger       *zap.Logger
}

func NewCreateRegistrationPeriodUsecase(
	periodRepo repository.RegistrationPeriodRepository,
	semesterRepo repository.SemesterRepository,
	cacheService service.CacheService,
	logger *zap.Logger,
) *CreateRegistrationPeriodUsecase {
	return &CreateRegistrationPeriodUsecase{
		periodRepo:   periodRepo,
		semesterRepo: semesterRepo,
		cacheService: cacheService,
		logger:       logger,
	}
}

func dayBoundsUTC(semStart, semEnd time.Time, loc *time.Location) (time.Time, time.Time) {
	sLocal := semStart.In(loc)
	eLocal := semEnd.In(loc)

	startLocal := time.Date(sLocal.Year(), sLocal.Month(), sLocal.Day(), 0, 0, 0, 0, loc)
	endLocal := time.Date(eLocal.Year(), eLocal.Month(), eLocal.Day(), 23, 59, 59, 999_999_999, loc)

	return startLocal.UTC(), endLocal.UTC()
}

func (uc *CreateRegistrationPeriodUsecase) Execute(ctx context.Context, req *dto.CreateRegistrationPeriodReq) (*dto.RegistrationPeriodsRes, error) {
	sem, err := uc.semesterRepo.GetSemesterById(ctx, req.SemesterID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, response.NewValidationError(map[string]string{"semester_id": "not found"})
	} else if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get semester: %w", err))
	}

	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	semesterStartUTC, semesterEndUTC := dayBoundsUTC(sem.StartDate, sem.EndDate, loc)

	startUTC := req.StartDate.UTC().Truncate(time.Second)
	endUTC := req.EndDate.UTC().Truncate(time.Second)

	if !endUTC.After(startUTC) {
		return nil, response.NewValidationError(map[string]string{
			"end_date": "must be after start_date",
		})
	}

	if startUTC.Before(semesterStartUTC) || endUTC.After(semesterEndUTC) {
		return nil, response.NewValidationError(map[string]string{
			"date_range": "must be within the semester date range",
		})
	}

	if endUTC.Before(time.Now().UTC()) {
		return nil, response.NewValidationError(map[string]string{
			"end_date": "cannot be in the past",
		})
	}

	createdPeriod, err := uc.periodRepo.CreateRegistrationPeriod(ctx, &entity.RegistrationPeriods{
		SemesterID:        req.SemesterID,
		PeriodName:        req.PeriodName,
		PeriodDescription: req.PeriodDescription,
		StartDate:         startUTC,
		EndDate:           endUTC,
		IsActive:          req.IsActive,
	})
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create registration period: %w", err))
	}

	// Invalidate semester-specific cache
	if err := uc.cacheService.InvalidateRegistrationPeriodsBySemester(ctx, req.SemesterID); err != nil {
		uc.logger.Warn("Failed to invalidate registration periods cache after create",
			zap.Int32("semester_id", req.SemesterID), zap.Error(err))
	}

	return &dto.RegistrationPeriodsRes{
		PeriodID:          createdPeriod.PeriodID,
		SemesterID:        createdPeriod.SemesterID,
		SemesterCode:      sem.SemesterCode,
		SemesterName:      sem.SemesterName,
		PeriodName:        createdPeriod.PeriodName,
		PeriodDescription: createdPeriod.PeriodDescription,
		StartDate:         createdPeriod.StartDate,
		EndDate:           createdPeriod.EndDate,
		IsActive:          createdPeriod.IsActive,
	}, nil
}
