package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type semesterRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// ListSemesters implements [repository.SemesterRepository].
func (rr *semesterRepository) ListSemesters(ctx context.Context) ([]*entity.Semester, error) {
	results, err := rr.readQueries.GetAllSemesters(ctx, sqlc.GetAllSemestersParams{
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list semesters: %w", err)
	}
	
	var semesters []*entity.Semester
	for _, result := range results {
		semesters = append(semesters, &entity.Semester{
			SemesterID:   result.SemesterID,
			SemesterCode: result.SemesterCode,
			SemesterName: result.SemesterName,
			StartDate:    result.StartDate,
			EndDate:      result.EndDate,
			IsActive:     result.IsActive,
		})
	}
	return semesters, nil
}

// CreateSemester implements [repository.SemesterRepository].
func (rr *semesterRepository) CreateSemester(ctx context.Context, semester *entity.Semester) (*entity.Semester, error) {
	params := sqlc.CreateSemesterParams{
		SemesterCode: semester.SemesterCode,
		SemesterName: semester.SemesterName,
		StartDate:    semester.StartDate,
		EndDate:      semester.EndDate,
		IsActive:     semester.IsActive,
	}

	result, err := rr.writeQueries.CreateSemester(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create semester: %w", err)
	}
	return &entity.Semester{
		SemesterID:   result.SemesterID,
		SemesterCode: result.SemesterCode,
		SemesterName: result.SemesterName,
		StartDate:    result.StartDate,
		EndDate:      result.EndDate,
		IsActive:     result.IsActive,
	}, nil
}

// GetSemesterById implements [repository.SemesterRepository].
func (rr *semesterRepository) GetSemesterById(ctx context.Context, semesterID int32) (*entity.Semester, error) {
	result, err := rr.readQueries.GetSemesterById(ctx, semesterID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("semester not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get semester by ID: %w", err)
	}

	return &entity.Semester{
		SemesterID:   result.SemesterID,
		SemesterCode: result.SemesterCode,
		SemesterName: result.SemesterName,
		StartDate:    result.StartDate,
		EndDate:      result.EndDate,
		IsActive:     result.IsActive,
	}, nil
}

func NewSemesterRepository(writeDB, readDB *sql.DB) repository.SemesterRepository {
	return &semesterRepository{
		writeDB:      writeDB,
		readDB:       readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}
