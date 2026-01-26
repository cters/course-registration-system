package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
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

	// Get period to know the semester for cache invalidation
	period, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}

	if err := r.periodRepo.SetRegistrationPeriodActive(ctx, periodID, false); err != nil {
		return response.NewInternalServerError(fmt.Errorf("close registration period: %w", err))
	}

	// Invalidate semester-specific cache
	if err := r.cacheService.InvalidateRegistrationPeriodsBySemester(ctx, period.SemesterID); err != nil {
		r.logger.Warn(
			"Failed to invalidate registration periods cache after close",
			zap.Int32("semester_id", period.SemesterID),
			zap.Error(err),
		)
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

	// Invalidate semester-specific cache
	if err := r.cacheService.InvalidateRegistrationPeriodsBySemester(ctx, req.SemesterID); err != nil {
		r.logger.Warn(
			"Failed to invalidate registration periods cache after create",
			zap.Int32("semester_id", req.SemesterID),
			zap.Error(err),
		)
		// Don't fail the operation if cache invalidation fails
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
func (r *registrationPeriodService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if periodID == 0 {
		return nil, response.NewValidationError("period_id is required")
	}

	v, err, _ := r.sf.Do(
		fmt.Sprintf("GetRegistrationPeriodById:%d", periodID),
		func() (interface{}, error) {
			return r.cacheService.GetRegistrationPeriodById(ctx, periodID)
		},
	)

	if err != nil {
		return nil, err
	}

	return v.(*dto.RegistrationPeriodsRes), nil
}

// GetRegistrationPeriodsWithFilter implements [RegistrationPeriodService].
func (r *registrationPeriodService) GetRegistrationPeriodsWithFilter(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error) {
	if filter == nil {
		return nil, response.NewValidationError("filter is required")
	}

	// Set defaults
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	// Use cache service for filtered queries (with singleflight for deduplication)
	v, err, _ := r.sf.Do(
		fmt.Sprintf("GetRegistrationPeriodsFiltered:sem_%v:act_%v:p_%d:l_%d", filter.SemesterID, filter.IsActive, filter.Page, filter.Limit),
		func() (interface{}, error) {
			return r.cacheService.GetRegistrationPeriodsFiltered(ctx, filter)
		},
	)

	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration periods: %w", err))
	}

	return v.(*dto.PaginatedRegistrationPeriodsRes), nil
}

// GetRegistrationPeriods implements [RegistrationPeriodService].
func (r *registrationPeriodService) GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*dto.RegistrationPeriodsRes, error) {
	v, err, _ := r.sf.Do(
		fmt.Sprintf("GetRegistrationPeriods:%v", isActive),
		func() (interface{}, error) {
			return r.cacheService.GetRegistrationPeriods(ctx, isActive)
		},
	)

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

	// Get period to know the semester for cache invalidation
	period, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}

    if err := r.periodRepo.SetRegistrationPeriodActive(ctx, periodID, true); err != nil {
		return response.NewInternalServerError(fmt.Errorf("open registration period: %w", err))
    }

	// Invalidate semester-specific cache
	if err := r.cacheService.InvalidateRegistrationPeriodsBySemester(ctx, period.SemesterID); err != nil {
		r.logger.Warn(
			"Failed to invalidate registration periods cache after open",
			zap.Int32("semester_id", period.SemesterID),
			zap.Error(err),
		)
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
