package registration

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type GetRegistrationResultUsecase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewGetRegistrationResultUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *GetRegistrationResultUsecase {
	return &GetRegistrationResultUsecase{
		regisRepo: regisRepo,
		logger:    logger,
	}
}

func (r *GetRegistrationResultUsecase) Execute(ctx context.Context, periodID int32) ([]*dto.RegistrationResult, error) {
	registrations, err := r.regisRepo.FindByPeriodID(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration results: %w", err))
	}

	out := make([]*dto.RegistrationResult, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationResult{
			ID:               reg.RegistrationID,
			StudentID:        reg.StudentID,
			ClassID:          reg.ClassID,
			RegistrationDate: reg.RegistrationDate,
			Status:           string(reg.RegistrationStatus),
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		})
	}
	return out, nil
}