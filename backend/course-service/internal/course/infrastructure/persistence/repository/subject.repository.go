package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
)

type subjectRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

func (sr *subjectRepository) SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*entity.Subject, error) {
	subjects, err := sr.readQueries.SearchSubjectsByCode(ctx, subjectCode)
	if err != nil {
		return nil, err
	}

	var result []*entity.Subject
	for _, s := range subjects {
		var notes string
		if s.SubjectNote.Valid {
			notes = s.SubjectNote.String
		}
		result = append(result, &entity.Subject{
			SubjectID:     s.SubjectID,
			SubjectTitle:  s.SubjectTitle,
			SubjectCredit: s.SubjectCredit,
			SubjectNote:   notes,
		})
	}

	return result, nil
}

func NewSubjectRepository(writeDB *sql.DB, readDB *sql.DB) repository.SubjectRepository {
	return &subjectRepository{
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
		writeDB:      writeDB,
		readDB:       readDB,
	}
}

func (sr *subjectRepository) GetAllSubjects(ctx context.Context) ([]*entity.Subject, error) {
	rows, err := sr.readQueries.GetAllSubject(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*entity.Subject, 0, len(rows))
	for _, s := range rows {
		var notes string
		if s.SubjectNote.Valid {
			notes = s.SubjectNote.String
		}
		result = append(result, &entity.Subject{
			SubjectID:     s.SubjectID,
			SubjectTitle:  s.SubjectTitle,
			SubjectCredit: s.SubjectCredit,
			SubjectNote:   notes,
		})
	}
	return result, nil
}

func (sr *subjectRepository) CheckSubjectExists(ctx context.Context, subjectID string) (bool, error) {
	count, err := sr.readQueries.CheckSubjectExist(ctx, subjectID)
	if count == 0 || err != nil {
		return false, err
	}
	return true, nil
}

func (r *subjectRepository) GetAllSubjectRuleFacts(ctx context.Context) ([]*entity.SubjectRuleFact, error) {
	query := `
SELECT 
subject_id,
subject_title,
subject_credit,
subject_graduation_type,
subject_type,
subject_level,
required_credit_ratio,
require_foreign_language,
required_prerequisites,
required_corequisites
FROM mv_subject_rule_facts
`

	rows, err := r.readDB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all subject rule facts: %w", err)
	}
	defer rows.Close()

	var result []*entity.SubjectRuleFact
	for rows.Next() {
		var fact entity.SubjectRuleFact
		var gradType, subjType sql.NullString

		var preReqs, coReqs []string

		if err := rows.Scan(
			&fact.SubjectID,
			&fact.SubjectTitle,
			&fact.SubjectCredit,
			&gradType,
			&subjType,
			&fact.SubjectLevel,
			&fact.RequiredCreditRatio,
			&fact.RequireForeignLang,
			pq.Array(&preReqs),
			pq.Array(&coReqs),
		); err != nil {
			continue // skip errors or handle them
		}

		fact.SubjectGraduationType = gradType.String
		fact.SubjectType = subjType.String
		fact.RequiredPrerequisites = preReqs
		fact.RequiredCorequisites = coReqs

		result = append(result, &fact)
	}

	return result, nil
}
