package period

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type GetRegistrationPeriodByIdUsecase struct {
	cacheService service.CacheService
	logger       *zap.Logger
	sf           singleflight.Group
}

func NewGetRegistrationPeriodByIdUsecase(
	cacheService service.CacheService,
	logger *zap.Logger,
) *GetRegistrationPeriodByIdUsecase {
	return &GetRegistrationPeriodByIdUsecase{
		cacheService: cacheService,
		logger:       logger,
	}
}

func (uc *GetRegistrationPeriodByIdUsecase) Execute(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if periodID == 0 {
		return nil, response.NewValidationError("period_id is required")
	}

	v, err, _ := uc.sf.Do(
		fmt.Sprintf("GetRegistrationPeriodById:%d", periodID),
		func() (interface{}, error) {
			return uc.cacheService.GetRegistrationPeriodById(ctx, periodID)
		},
	)
	if err != nil {
		return nil, err
	}

	return v.(*dto.RegistrationPeriodsRes), nil
}
