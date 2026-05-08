package semester

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type CreateSemesterUsecase struct {
	semesterRepo repository.SemesterRepository
	logger       *zap.Logger
}

func NewCreateSemesterUsecase(
	semesterRepo repository.SemesterRepository,
	logger *zap.Logger,
) *CreateSemesterUsecase {
	return &CreateSemesterUsecase{
		semesterRepo: semesterRepo,
		logger:       logger,
	}
}

func (uc *CreateSemesterUsecase) Execute(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error) {
	if req == nil {
		return nil, response.NewValidationError("payload is required")
	}

	startUTC := req.StartDate.UTC()
	endUTC := req.EndDate.UTC()
	if !endUTC.After(startUTC) {
		return nil, response.NewValidationError(map[string]string{
			"end_date": "must be after start_date",
		})
	}

	createdSemester, err := uc.semesterRepo.CreateSemester(ctx, &entity.Semester{
		SemesterCode: req.SemesterCode,
		SemesterName: req.SemesterName,
		StartDate:    startUTC,
		EndDate:      endUTC,
		IsActive:     req.IsActive,
	})
	if err != nil {
		uc.logger.Error("CreateSemester error",
			zap.Error(err),
			zap.String("code", req.SemesterCode),
			zap.String("name", req.SemesterName),
			zap.Time("startDate", startUTC),
			zap.Time("endDate", endUTC))
		return nil, response.NewInternalServerError(fmt.Errorf("create semester: %w", err))
	}

	return &dto.CreateSemesterRes{
		SemesterID:   createdSemester.SemesterID,
		SemesterCode: createdSemester.SemesterCode,
		SemesterName: createdSemester.SemesterName,
		StartDate:    createdSemester.StartDate,
		EndDate:      createdSemester.EndDate,
		IsActive:     createdSemester.IsActive,
		CreatedAt:    createdSemester.CreatedAt,
		UpdatedAt:    createdSemester.UpdatedAt,
	}, nil
}
