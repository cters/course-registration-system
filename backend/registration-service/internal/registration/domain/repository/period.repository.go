package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationPeriodRepository interface {
	// Get registration periods with advanced filtering and pagination
	GetRegistrationPeriodsWithFilter(ctx context.Context, semesterID *int32, isActive *bool, offset int64, limit int32) ([]*entity.RegistrationPeriods, int64, error)

	// Get registration periods, optionally filtered by active status (deprecated, use GetRegistrationPeriodsWithFilter)
	GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*entity.RegistrationPeriods, error)

	CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error)

	// Update active state of a registration period
	SetRegistrationPeriodActive(ctx context.Context, periodID int32, isActive bool) error

	// Get registration period by ID
	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error)
}