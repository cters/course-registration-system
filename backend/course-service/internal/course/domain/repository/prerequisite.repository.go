package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type PrerequisiteRepository interface {
	// GetPrerequisitesByType retrieves all prerequisites of a specific type for a subject
	GetPrerequisitesByType(ctx context.Context, subjectID string, prerequisiteType string) ([]*entity.PrerequisiteSubject, error)
}
