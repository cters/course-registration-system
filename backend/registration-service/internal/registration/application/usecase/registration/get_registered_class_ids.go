package registration

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type GetRegisteredClassIDsUsecase struct {
	logger    *zap.Logger
	regisRepo repository.RegistrationRepository
}

func NewGetRegisteredClassIDsUseCase(
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
) *GetRegisteredClassIDsUsecase {
	return &GetRegisteredClassIDsUsecase{
		logger:    logger,
		regisRepo: regisRepo,
	}
}

func (r *GetRegisteredClassIDsUsecase) Execute(ctx context.Context, studentID string, periodID int32) ([]int32, error) {
	registrationIDs, err := r.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student: %w", err))
	}

	// Lấy danh sách lớp đã đăng ký trong học kỳ
	classIDs := []int32{}
	for _, reg := range registrationIDs {
		classIDs = append(classIDs, reg.ClassID)
	}

	return classIDs, nil
}