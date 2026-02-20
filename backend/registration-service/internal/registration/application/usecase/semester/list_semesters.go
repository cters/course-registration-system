package semester

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type ListSemestersUsecase struct {
	semesterRepo repository.SemesterRepository
	logger       *zap.Logger
}

func NewListSemestersUsecase(
	semesterRepo repository.SemesterRepository,
	logger *zap.Logger,
) *ListSemestersUsecase {
	return &ListSemestersUsecase{
		semesterRepo: semesterRepo,
		logger:       logger,
	}
}

func (uc *ListSemestersUsecase) Execute(ctx context.Context) (*dto.SemestersRes, error) {
	semesters, err := uc.semesterRepo.ListSemesters(ctx)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("list semesters: %w", err))
	}

	var semesterDTOs []dto.SemesterRes
	for _, sem := range semesters {
		semesterDTOs = append(semesterDTOs, dto.SemesterRes{
			SemesterID:   sem.SemesterID,
			SemesterCode: sem.SemesterCode,
			SemesterName: sem.SemesterName,
			StartDate:    sem.StartDate,
			EndDate:      sem.EndDate,
			IsActive:     sem.IsActive,
		})
	}

	return &dto.SemestersRes{
		Semesters: semesterDTOs,
	}, nil
}
