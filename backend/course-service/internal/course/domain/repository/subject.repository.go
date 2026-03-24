package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type SubjectRepository interface {
	CheckSubjectExists(ctx context.Context, subjectID string) (bool, error)
	SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*entity.Subject, error)
	GetAllSubjects(ctx context.Context) ([]*entity.Subject, error)
	GetAllSubjectRuleFacts(ctx context.Context) ([]*entity.SubjectRuleFact, error)
}
