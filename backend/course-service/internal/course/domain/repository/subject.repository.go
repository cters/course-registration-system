package repository

import "context"

type SubjectRepository interface {
	CheckSubjectExists(ctx context.Context, subjectID string) (bool, error)
}