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

type GetRegistrationPeriodsUsecase struct {
	cacheService service.CacheService
	logger       *zap.Logger
	sf           singleflight.Group
}

func NewGetRegistrationPeriodsUsecase(
	cacheService service.CacheService,
	logger *zap.Logger,
) *GetRegistrationPeriodsUsecase {
	return &GetRegistrationPeriodsUsecase{
		cacheService: cacheService,
		logger:       logger,
	}
}

func (uc *GetRegistrationPeriodsUsecase) Execute(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error) {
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

	v, err, _ := uc.sf.Do(
		fmt.Sprintf("GetRegistrationPeriodsFiltered:sem_%v:act_%v:p_%d:l_%d", filter.SemesterID, filter.IsActive, filter.Page, filter.Limit),
		func() (interface{}, error) {
			return uc.cacheService.GetRegistrationPeriodsFiltered(ctx, filter)
		},
	)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration periods: %w", err))
	}

	return v.(*dto.PaginatedRegistrationPeriodsRes), nil
}
