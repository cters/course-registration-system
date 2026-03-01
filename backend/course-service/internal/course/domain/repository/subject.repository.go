package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type SubjectRepository interface {
	CheckSubjectExists(ctx context.Context, subjectID string) (bool, error)
	SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*entity.Subject, error)
	// GetAllSubjects trả về toàn bộ môn học, dùng để warm up in-memory search cache.
	GetAllSubjects(ctx context.Context) ([]*entity.Subject, error)
}