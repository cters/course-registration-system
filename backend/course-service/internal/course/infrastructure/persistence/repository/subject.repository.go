package repository

import (
	"context"
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
)

type subjectRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func (sr *subjectRepository) SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*entity.Subject, error) {
	subjects, err := sr.queries.SearchSubjectsByCode(ctx, subjectCode)
	if err != nil {
		return nil, err
	}

	var result []*entity.Subject
	for _, s := range subjects {
		result = append(result, &entity.Subject{
			SubjectID:      s.SubjectID,
			SubjectTitle: 	s.SubjectTitle,
			SubjectNote:   	s.SubjectNote,
			SubjectCredit:	s.SubjectCredit,
		})
	}

	return result, nil
}

func NewSubjectRepository(db *sql.DB) repository.SubjectRepository {
	return &subjectRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (sr *subjectRepository) CheckSubjectExists(ctx context.Context, subjectID string) (bool, error) {
	count, err := sr.queries.CheckSubjectExist(ctx, subjectID)
	if count == 0 || err != nil {
		return false, err
	}
	return true, nil
}
