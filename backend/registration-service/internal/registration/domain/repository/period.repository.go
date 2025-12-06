package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationPeriodRepository interface {
	GetRegistrationPeriods(ctx context.Context) ([]*entity.RegistrationPeriods, error)

	CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error)

	// Update active state of a registration period
	SetRegistrationPeriodActive(ctx context.Context, periodID int32, isActive bool) error

	// Get registration period by ID
	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error)
}