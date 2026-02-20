package semester

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type GetSemesterByIDUsecase struct {
	semesterRepo repository.SemesterRepository
	logger       *zap.Logger
}

func NewGetSemesterByIDUsecase(
	semesterRepo repository.SemesterRepository,
	logger *zap.Logger,
) *GetSemesterByIDUsecase {
	return &GetSemesterByIDUsecase{
		semesterRepo: semesterRepo,
		logger:       logger,
	}
}

func (uc *GetSemesterByIDUsecase) Execute(ctx context.Context, semesterID int32) (*dto.SemesterRes, error) {
	sem, err := uc.semesterRepo.GetSemesterById(ctx, semesterID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError(fmt.Sprintf("semester with ID %d not found", semesterID))
		}
		return nil, response.NewInternalServerError(fmt.Errorf("get semester by id: %w", err))
	}

	return &dto.SemesterRes{
		SemesterID:   sem.SemesterID,
		SemesterCode: sem.SemesterCode,
		SemesterName: sem.SemesterName,
		StartDate:    sem.StartDate,
		EndDate:      sem.EndDate,
		IsActive:     sem.IsActive,
	}, nil
}
