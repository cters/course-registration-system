package repository

import (
	"context"
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
)

type subjectRepository struct {
	db *sql.DB
	queries *sqlc.Queries
}

func NewSubjectRepository(db *sql.DB) repository.SubjectRepository {
	return &subjectRepository{
		queries: sqlc.New(db),
		db: db,
	}
}



func (sr *subjectRepository) CheckSubjectExists(ctx context.Context, subjectID string) (bool, error) {
	count, err := sr.queries.CheckSubjectExist(ctx, subjectID)
	if count == 0 || err != nil {
		return false, err
	}
	return true, nil
}