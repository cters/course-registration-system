package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/bitmask"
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

// GetSubjectPrerequisiteMasks returns the bitmask indices for all prerequisites of a subject
// This computes:
// - RequiredMask: OR of all required (tiên quyết) subjects' bitmask indices
// - ParallelMask: OR of all corequisite (song hành) subjects' bitmask indices
// - RecommendedMask: OR of all recommended subjects' bitmask indices
func (r *prerequisiteRepository) GetSubjectPrerequisiteMasks(ctx context.Context, subjectID string) (*repository.SubjectPrerequisiteMasks, error) {
	// First, get the subject's own bitmask_index
	var result repository.SubjectPrerequisiteMasks
	result.SubjectID = subjectID

	// Get the subject's bitmask_index - returns NULL if not a prerequisite
	subjectQuery := `SELECT bitmask_index FROM go_subject WHERE subject_id = $1`
	var bitmaskIndex sql.NullInt16
	err := r.readDB.QueryRowContext(ctx, subjectQuery, subjectID).Scan(&bitmaskIndex)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("subject not found: %s", subjectID)
		}
		return nil, fmt.Errorf("failed to get subject bitmask index: %w", err)
	}

	// If subject is not a prerequisite (no bitmask index), use -1 as sentinel
	if !bitmaskIndex.Valid {
		result.BitmaskIndex = -1
	} else {
		result.BitmaskIndex = bitmaskIndex.Int16
	}

	// Query to get all prerequisites with their bitmask indices and types
	query := `
SELECT 
    p.prerequisite_type,
    COALESCE(s.bitmask_index, -1) as prereq_bitmask_index
FROM go_prerequisite p
INNER JOIN go_subject s ON p.prerequisite_id = s.subject_id
WHERE p.subject_id = $1 AND s.bitmask_index IS NOT NULL
ORDER BY p.prerequisite_type, s.bitmask_index
`
	rows, err := r.readDB.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get prerequisite masks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var prereqType string
		var bitmaskIndex int16
		err = rows.Scan(&prereqType, &bitmaskIndex)
		if err != nil {
			return nil, fmt.Errorf("failed to scan prerequisite: %w", err)
		}

		if bitmaskIndex >= 0 {
			switch prereqType {
			case "prerequisite":
				result.RequiredMask = bitmask.Set(result.RequiredMask, int(bitmaskIndex))
			case "corequisite":
				result.ParallelMask = bitmask.Set(result.ParallelMask, int(bitmaskIndex))
			case "recommended":
				result.RecommendedMask = bitmask.Set(result.RecommendedMask, int(bitmaskIndex))
			}
		}
	}

	return &result, rows.Err()
}
