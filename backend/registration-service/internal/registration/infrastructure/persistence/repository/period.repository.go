package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type registrationPeriodRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// CreateRegistrationPeriod implements [repository.RegistrationPeriodRepository].
func (r *registrationPeriodRepository) CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error) {
	params := sqlc.CreateRegistrationPeriodParams{
		SemesterID:        period.SemesterID,
		PeriodName:        period.PeriodName,
		PeriodDescription: period.PeriodDescription,
		StartDate:         period.StartDate,
		EndDate:           period.EndDate,
		IsActive:          period.IsActive,
	}

	result, err := r.writeQueries.CreateRegistrationPeriod(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration period: %w", err)
	}

	return &entity.RegistrationPeriods{
		PeriodID:          result.PeriodID,
		SemesterID:        result.SemesterID,
		PeriodName:        result.PeriodName,
		PeriodDescription: result.PeriodDescription,
		StartDate:         result.StartDate,
		EndDate:           result.EndDate,
		IsActive:          result.IsActive,
	}, nil
}

// GetRegistrationPeriodById implements [repository.RegistrationPeriodRepository].
func (r *registrationPeriodRepository) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error) {
	result, err := r.readQueries.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("registration period not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get registration period by ID: %w", err)
	}

	return &entity.RegistrationPeriods{
		PeriodID:          result.PeriodID,
		SemesterID:        result.SemesterID,
		PeriodName:        result.PeriodName,
		PeriodDescription: result.PeriodDescription,
		StartDate:         result.StartDate,
		EndDate:           result.EndDate,
		IsActive:          result.IsActive,
	}, nil
}

// GetRegistrationPeriods implements [repository.RegistrationPeriodRepository].
func (r *registrationPeriodRepository) GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*entity.RegistrationPeriods, error) {
	var registrationPeriods []*entity.RegistrationPeriods

	if isActive != nil {
		// Use filtered query when active status is specified
		results, err := r.readQueries.GetRegistrationPeriodsByActive(ctx, *isActive)
		if err != nil {
			return nil, fmt.Errorf("failed to get registration periods: %w", err)
		}

		for _, result := range results {
			registrationPeriods = append(registrationPeriods, &entity.RegistrationPeriods{
				PeriodID:          result.PeriodID,
				SemesterID:        result.SemesterID,
				SemesterCode:      result.SemesterCode,
				SemesterName:      result.SemesterName,
				PeriodName:        result.PeriodName,
				PeriodDescription: result.PeriodDescription,
				StartDate:         result.StartDate,
				EndDate:           result.EndDate,
				IsActive:          result.IsActive,
			})
		}
	} else {
		// Use unfiltered query when no filter is specified
		results, err := r.readQueries.GetRegistrationPeriods(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get registration periods: %w", err)
		}

		for _, result := range results {
			registrationPeriods = append(registrationPeriods, &entity.RegistrationPeriods{
				PeriodID:          result.PeriodID,
				SemesterID:        result.SemesterID,
				SemesterCode:      result.SemesterCode,
				SemesterName:      result.SemesterName,
				PeriodName:        result.PeriodName,
				PeriodDescription: result.PeriodDescription,
				StartDate:         result.StartDate,
				EndDate:           result.EndDate,
				IsActive:          result.IsActive,
			})
		}
	}

	return registrationPeriods, nil
}

// GetRegistrationPeriodsWithFilter implements [repository.RegistrationPeriodRepository].
func (r *registrationPeriodRepository) GetRegistrationPeriodsWithFilter(ctx context.Context, semesterID *int32, isActive *bool, offset int64, limit int32) ([]*entity.RegistrationPeriods, int64, error) {
	// Convert to sql.Null types
	semesterIDParam := sql.NullInt32{}
	if semesterID != nil {
		semesterIDParam = sql.NullInt32{Int32: *semesterID, Valid: true}
	}

	isActiveParam := sql.NullBool{}
	if isActive != nil {
		isActiveParam = sql.NullBool{Bool: *isActive, Valid: true}
	}

	// Fetch filtered periods
	filteredParams := sqlc.GetRegistrationPeriodsFilteredParams{
		Limit:      limit,
		Offset:     int32(offset),
		SemesterID: semesterIDParam,
		IsActive:   isActiveParam,
	}

	results, err := r.readQueries.GetRegistrationPeriodsFiltered(ctx, filteredParams)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get filtered registration periods: %w", err)
	}

	// Get total count with same filters
	countParams := sqlc.CountRegistrationPeriodsFilteredParams{
		SemesterID: semesterIDParam,
		IsActive:   isActiveParam,
	}

	countResult, err := r.readQueries.CountRegistrationPeriodsFiltered(ctx, countParams)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count filtered registration periods: %w", err)
	}

	var registrationPeriods []*entity.RegistrationPeriods
	for _, result := range results {
		registrationPeriods = append(registrationPeriods, &entity.RegistrationPeriods{
			PeriodID:          result.PeriodID,
			SemesterID:        result.SemesterID,
			SemesterCode:      result.SemesterCode,
			SemesterName:      result.SemesterName,
			PeriodName:        result.PeriodName,
			PeriodDescription: result.PeriodDescription,
			StartDate:         result.StartDate,
			EndDate:           result.EndDate,
			IsActive:          result.IsActive,
		})
	}

	return registrationPeriods, countResult, nil
}

// SetRegistrationPeriodActive implements [repository.RegistrationPeriodRepository].
func (r *registrationPeriodRepository) SetRegistrationPeriodActive(ctx context.Context, periodID int32, isActive bool) error {
	_, err := r.writeDB.ExecContext(ctx,
		"UPDATE go_registration_periods SET is_active = $1, updated_at = CURRENT_TIMESTAMP WHERE period_id = $2",
		isActive, periodID,
	)
	if err != nil {
		return fmt.Errorf("failed to update registration period active state: %w", err)
	}
	return nil
}

func NewRegistrationPeriodRepository(writeDB, readDB *sql.DB) repository.RegistrationPeriodRepository {
	return &registrationPeriodRepository{
		writeDB:      writeDB,
		readDB:       readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}
