package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
)

type prerequisiteRepository struct {
	writeDB *sql.DB
	readDB  *sql.DB
}

func NewPrerequisiteRepository(writeDB, readDB *sql.DB) repository.PrerequisiteRepository {
	return &prerequisiteRepository{
		writeDB: writeDB,
		readDB:  readDB,
	}
}

func (r *prerequisiteRepository) GetPrerequisitesByType(ctx context.Context, subjectID string, prerequisiteType string) ([]*entity.PrerequisiteSubject, error) {
	query := `
		SELECT 
			s.subject_id,
			s.subject_id,
			s.subject_title,
			s.subject_credit,
			s.subject_type
		FROM go_prerequisite p
		INNER JOIN go_subject s ON p.prerequisite_id = s.subject_id
		WHERE p.subject_id = $1 AND p.prerequisite_type = $2
		ORDER BY s.subject_id
	`
	rows, err := r.readDB.QueryContext(ctx, query, subjectID, prerequisiteType)
	if err != nil {
		return nil, fmt.Errorf("failed to get prerequisites: %w", err)
	}
	defer rows.Close()

	var result []*entity.PrerequisiteSubject
	for rows.Next() {
		var ps entity.PrerequisiteSubject
		err = rows.Scan(
			&ps.SubjectID,
			&ps.SubjectCode,
			&ps.SubjectName,
			&ps.SubjectCredit,
			&ps.SubjectType,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan prerequisite: %w", err)
		}
		result = append(result, &ps)
	}
	return result, rows.Err()
}
