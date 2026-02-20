package registration

import (
	"context"
	"fmt"
	"net/http"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type CheckUserRegisteredClassUsecase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewCheckUserRegisteredClassUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *CheckUserRegisteredClassUsecase {
	return &CheckUserRegisteredClassUsecase{
		regisRepo: regisRepo,
		logger:    logger,
	}
}

func (r *CheckUserRegisteredClassUsecase) Execute(ctx context.Context, classID int32, studentID string) (int, error) {
	regisFound, err := r.regisRepo.Exists(ctx, studentID, classID)
	if err != nil {
		return http.StatusInternalServerError, response.NewInternalServerError(fmt.Errorf("check registration: %w", err))
	}
	if regisFound {
		return http.StatusConflict, response.NewConflictError(fmt.Sprintf("student %s already registered class %d", studentID, classID))
	}
	return http.StatusOK, nil
}