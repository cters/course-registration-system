package registration

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type GetClassEnrollmentCountsUsecase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewGetClassEnrollmentCountsUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *GetClassEnrollmentCountsUsecase {
	return &GetClassEnrollmentCountsUsecase{
		logger:    logger,
		regisRepo: regisRepo,
	}
}

func (r *GetClassEnrollmentCountsUsecase) Execute(ctx context.Context, classIDs []int32) (map[int32]int32, error){
	counts, err := r.regisRepo.CountByClasses(ctx, classIDs)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get class enrollment counts: %w", err))
	}
	return counts, nil
}