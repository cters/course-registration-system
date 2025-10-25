package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/sqlc"
)

type instructorRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func (r *instructorRepository) GetInstructorById(ctx context.Context, instructorID string) (*entity.Instructor, error) {
	result, err := r.queries.GetInstructorById(ctx, instructorID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("instructor not found")
		}
		return nil, fmt.Errorf("failed to get instructor by id: %w", err)
	}

	return &entity.Instructor{
		InstructorID:           result.InstructorID,
		InstructorDepartmentID: result.InstructorDepartmentID,
		InstructorHireDate:     result.InstructorHireDate,
		InstructorTitle:        result.InstructorTitle,
		UserID:                 int32(result.UserID),
		InstructorName:         result.InstructorName,
		InstructorEmail:        result.InstructorEmail,
	}, nil
}

func (r *instructorRepository) GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*entity.Instructor, error) {
	results, err := r.queries.GetInstructorsByIds(ctx, instructorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructors by ids: %w", err)
	}

	instructors := make([]*entity.Instructor, 0, len(results))
	for _, result := range results {
		instructors = append(instructors, &entity.Instructor{
			InstructorID:           result.InstructorID,
			InstructorDepartmentID: result.InstructorDepartmentID,
			InstructorHireDate:     result.InstructorHireDate,
			InstructorTitle:        result.InstructorTitle,
			UserID:                 int32(result.UserID),
			InstructorName:         result.InstructorName,
			InstructorEmail:        result.InstructorEmail,
		})
	}

	return instructors, nil
}

func NewInstructorRepository(db *sql.DB) repository.InstructorRepository {
	return &instructorRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}
