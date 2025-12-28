package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type registrationPeriodService struct {
	periodRepo   repository.RegistrationPeriodRepository
	semesterRepo repository.SemesterRepository
	cacheService service.CacheService
	config       setting.Config
	logger       *zap.Logger
	redisClient  *redis.Client
	sf           singleflight.Group
}

func dayBoundsUTC(semStart, semEnd time.Time, loc *time.Location) (time.Time, time.Time) {
	sLocal := semStart.In(loc)
	eLocal := semEnd.In(loc)
	
	// Extract just the date and create boundaries
	startLocal := time.Date(sLocal.Year(), sLocal.Month(), sLocal.Day(), 0, 0, 0, 0, loc)
	endLocal := time.Date(eLocal.Year(), eLocal.Month(), eLocal.Day(), 23, 59, 59, 999_999_999, loc)
	
	// Convert to UTC for storage/comparison
	return startLocal.UTC(), endLocal.UTC()
}

// CloseRegistrationPeriod implements [RegistrationPeriodService].
func (r *registrationPeriodService) CloseRegistrationPeriod(ctx context.Context, periodID int32) error {
	if periodID == 0 {
		return response.NewValidationError("period_id is required")
	}
	if err := r.periodRepo.SetRegistrationPeriodActive(ctx, periodID, false); err != nil {
		return response.NewInternalServerError(fmt.Errorf("close registration period: %w", err))
	}
	return nil
}

// CreateRegistrationPeriod implements [RegistrationPeriodService].
func (r *registrationPeriodService) CreateRegistrationPeriod(ctx context.Context, req *dto.CreateRegistrationPeriodReq) (*dto.RegistrationPeriodsRes, error) {
	sem, err := r.semesterRepo.GetSemesterById(ctx, req.SemesterID)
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

	createdPeriod, err := r.periodRepo.CreateRegistrationPeriod(ctx, &entity.RegistrationPeriods{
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

	return &dto.RegistrationPeriodsRes{
		PeriodID:          createdPeriod.PeriodID,
		SemesterID:        createdPeriod.SemesterID,
		SemesterCode: 		sem.SemesterCode,
		SemesterName: 		sem.SemesterName,
		PeriodName:        createdPeriod.PeriodName,
		PeriodDescription: createdPeriod.PeriodDescription,
		StartDate:         createdPeriod.StartDate,
		EndDate:           createdPeriod.EndDate,
		IsActive:          createdPeriod.IsActive,
	}, nil
}

// GetRegistrationPeriodById implements [RegistrationPeriodService].
// Uses cache service for performance: TTL 24 hours for period + semester info
func (r *registrationPeriodService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if periodID == 0 {
		return nil, response.NewValidationError("period_id is required")
	}

	v, err, _ := r.sf.Do(fmt.Sprintf("GetRegistrationPeriodById:%d", periodID), func() (interface{}, error) {
		// Try to get period from cache first
		period, err := r.cacheService.GetPeriodInfo(ctx, periodID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, response.NewNotFoundError("period not found")
			}
			return nil, response.NewInternalServerError(fmt.Errorf("get period info: %w", err))
		}

		// Get semester from cache (avoids 2nd DB hit)
		semester, err := r.cacheService.GetSemesterInfo(ctx, period.SemesterID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, response.NewNotFoundError("semester not found")
			}
			return nil, response.NewInternalServerError(fmt.Errorf("get semester info: %w", err))
		}

		return &dto.RegistrationPeriodsRes{
			PeriodID:          period.PeriodID,
			SemesterID:        period.SemesterID,
			SemesterCode:      semester.SemesterCode,
			SemesterName:      semester.SemesterName,
			PeriodName:        period.PeriodName,
			PeriodDescription: period.PeriodDescription,
			StartDate:         period.StartDate,
			EndDate:           period.EndDate,
			IsActive:          period.IsActive,
		}, nil
	})

	if err != nil {
		// Unwrap the error if it's one of our custom errors
		return nil, err
	}

	return v.(*dto.RegistrationPeriodsRes), nil
}

// GetRegistrationPeriods implements [RegistrationPeriodService].
func (r *registrationPeriodService) GetRegistrationPeriods(ctx context.Context) ([]*dto.RegistrationPeriodsRes, error) {
	// Use singleflight to prevent cache stampede and reduce load
	v, err, _ := r.sf.Do("GetRegistrationPeriods", func() (interface{}, error) {
		registrations, err := r.cacheService.GetRegistrationPeriods(ctx)
		if err != nil {
			return nil, err
		}

		// Convert to DTOs inside singleflight so the work is done once for all waiting requests
		out := make([]*dto.RegistrationPeriodsRes, 0, len(registrations))
		for _, it := range registrations {
			out = append(out, &dto.RegistrationPeriodsRes{
				PeriodID:          it.PeriodID,
				SemesterID:        it.SemesterID,
				SemesterCode:      it.SemesterCode,
				SemesterName:      it.SemesterName,
				PeriodName:        it.PeriodName,
				PeriodDescription: it.PeriodDescription,
				StartDate:         it.StartDate,
				EndDate:           it.EndDate,
				IsActive:          it.IsActive,
			})
		}
		return out, nil
	})
	
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration periods: %w", err))
	}

	return v.([]*dto.RegistrationPeriodsRes), nil
}

// OpenRegistrationPeriod implements [RegistrationPeriodService].
func (r *registrationPeriodService) OpenRegistrationPeriod(ctx context.Context, periodID int32) error {
	if periodID == 0 {
		return response.NewValidationError("period_id is required")
    }
    if err := r.periodRepo.SetRegistrationPeriodActive(ctx, periodID, true); err != nil {
		return response.NewInternalServerError(fmt.Errorf("open registration period: %w", err))
    }
    return nil
}

func NewRegistrationPeriodService(
	periodRepo repository.RegistrationPeriodRepository,
	semesterRepo repository.SemesterRepository,
	cacheService service.CacheService,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) RegistrationPeriodService {
	return &registrationPeriodService{
		periodRepo:   periodRepo,
		semesterRepo: semesterRepo,
		cacheService: cacheService,
		config:       config,
		logger:       logger,
		redisClient:  redisClient,
	}
}
