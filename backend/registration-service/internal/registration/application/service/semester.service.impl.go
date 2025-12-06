package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type semesterService struct {
	semesterRepo repository.SemesterRepository
	config       setting.Config
	// tokenManager *auth.TokenManager
	logger      *zap.Logger
	redisClient *redis.Client
}

// GetSemesterByID implements [SemesterService].
func (r *semesterService) GetSemesterByID(ctx context.Context, semesterID int32) (*dto.SemesterRes, error) {
	sem, err := r.semesterRepo.GetSemesterById(ctx, semesterID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, response.NewNotFoundError(fmt.Sprintf("semester with ID %d not found", semesterID))
		}

		// Các loại lỗi khác → 500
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

// ListSemesters implements [SemesterService].
func (r *semesterService) ListSemesters(ctx context.Context) (*dto.SemestersRes, error) {
	semesters, err := r.semesterRepo.ListSemesters(ctx)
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

// CreateSemester implements [SemesterService].
func (r *semesterService) CreateSemester(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error) {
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

	createdSemester, err := r.semesterRepo.CreateSemester(ctx, &entity.Semester{
		SemesterCode: req.SemesterCode,
		SemesterName: req.SemesterName,
		StartDate:    startUTC,
		EndDate:      endUTC,
		IsActive:     req.IsActive,
	})
	if err != nil {
		r.logger.Error("CreateSemester error", 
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

func NewSemesterService(
	semesterRepo repository.SemesterRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) SemesterService {
	return &semesterService{
		semesterRepo: semesterRepo,
		config:       config,
		logger:       logger,
		redisClient:  redisClient,
	}
}
