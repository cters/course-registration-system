package repository

import (
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/domain/repository"
	sqlc "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/infrastructure/persistence/sqlc"
)

type operatorRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// func (sr *subjectRepository) CheckSubjectExists(ctx context.Context, subjectID string) (bool, error) {
// 	count, err := sr.queries.CheckSubjectExist(ctx, subjectID)
// 	if count == 0 || err != nil {
// 		return false, err
// 	}
// 	return true, nil
// }


func NewOperatorRepository(db *sql.DB) repository.OperatorRepository {
	return &operatorRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}