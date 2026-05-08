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

type GetStudentRegistrationsUsecase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewGetStudentRegistrationsUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *GetStudentRegistrationsUsecase {
	return &GetStudentRegistrationsUsecase{
		regisRepo: regisRepo,
		logger:    logger,
	}
}

func (r *GetStudentRegistrationsUsecase) Execute(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error) {
	registrations, err := r.regisRepo.FindByStudentID(ctx, studentID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get student registrations: %w", err))
	}
	out := make([]*dto.RegistrationRes, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationRes{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
		})
	}

	return out, nil
}