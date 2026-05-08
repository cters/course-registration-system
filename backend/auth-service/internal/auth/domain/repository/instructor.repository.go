package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
)

type InstructorRepository interface {
	GetInstructorById(ctx context.Context, instructorID string) (*entity.Instructor, error)
	GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*entity.Instructor, error)
}
