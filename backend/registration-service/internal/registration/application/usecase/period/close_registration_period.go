package period

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type CloseRegistrationPeriodUsecase struct {
	periodRepo   repository.RegistrationPeriodRepository
	cacheService service.CacheService
	logger       *zap.Logger
}

func NewCloseRegistrationPeriodUsecase(
	periodRepo repository.RegistrationPeriodRepository,
	cacheService service.CacheService,
	logger *zap.Logger,
) *CloseRegistrationPeriodUsecase {
	return &CloseRegistrationPeriodUsecase{
		periodRepo:   periodRepo,
		cacheService: cacheService,
		logger:       logger,
	}
}

func (uc *CloseRegistrationPeriodUsecase) Execute(ctx context.Context, periodID int32) error {
	if periodID == 0 {
		return response.NewValidationError("period_id is required")
	}

	// Get period to know the semester for cache invalidation
	period, err := uc.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}

	if err := uc.periodRepo.SetRegistrationPeriodActive(ctx, periodID, false); err != nil {
		return response.NewInternalServerError(fmt.Errorf("close registration period: %w", err))
	}

	// Invalidate semester-specific cache
	if err := uc.cacheService.InvalidateRegistrationPeriodsBySemester(ctx, period.SemesterID); err != nil {
		uc.logger.Warn("Failed to invalidate registration periods cache after close",
			zap.Int32("semester_id", period.SemesterID), zap.Error(err))
	}

	return nil
}
