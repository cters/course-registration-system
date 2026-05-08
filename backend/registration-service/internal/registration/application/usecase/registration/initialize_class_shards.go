package registration

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type InitializeClassShardsUseCase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewInitializeClassShardsUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *InitializeClassShardsUseCase {
	return &InitializeClassShardsUseCase{
		logger:    logger,
		regisRepo: regisRepo,
	}
}

func (uc *InitializeClassShardsUseCase) Execute(ctx context.Context, classID int32, totalCapacity int32) error {
	if err := uc.regisRepo.SyncClassCount(ctx, classID, totalCapacity); err != nil {
		uc.logger.Error("Failed to initialize class shards",
			zap.Int32("class_id", classID),
			zap.Int32("total_capacity", totalCapacity),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("initialize class shards: %w", err))
	}
	uc.logger.Info("Class shards initialized",
		zap.Int32("class_id", classID),
		zap.Int32("total_capacity", totalCapacity),
	)
	return nil
}
