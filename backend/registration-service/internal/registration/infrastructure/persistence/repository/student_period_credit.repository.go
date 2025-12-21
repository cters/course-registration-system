package repository

import (
	"context"
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type studentPeriodCreditRepository struct {
	writeDB *sql.DB
	readDB *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

func NewStudentPeriodCreditRepository(
	writeDB *sql.DB,
	readDB *sql.DB,
) repository.StudentPeriodCreditRepository {
	return &studentPeriodCreditRepository{
		writeDB: writeDB,	
		readDB:  readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}

// GetStudentPeriodCreditForUpdate fetches and locks aggregate row for update
// Returns error if lock timeout (SKIP LOCKED on high contention)
// Returns nil if row doesn't exist (caller should create)
func (r *studentPeriodCreditRepository) GetStudentPeriodCreditForUpdate(
	ctx context.Context,
	studentID string,
	periodID int32,
) (*entity.StudentPeriodCredit, error) {
	row, err := r.writeQueries.GetStudentPeriodCreditForUpdate(ctx, sqlc.GetStudentPeriodCreditForUpdateParams{
		StudentID: studentID,
		PeriodID:  periodID,
	})

	if err != nil {
		if err == sql.ErrNoRows {
			// Row doesn't exist (first enrollment in period)
			return nil, nil
		}
		return nil, err
	}

	return &entity.StudentPeriodCredit{
		StudentID:    row.StudentID,
		PeriodID:     row.PeriodID,
		TotalCredits: row.TotalCredits,
		MaxCredits:   row.MaxCredits,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}

// GetStudentPeriodCredit fetches aggregate without lock (read-only)
// Used for credit limit validation in read-heavy queries
func (r *studentPeriodCreditRepository) GetStudentPeriodCredit(
	ctx context.Context,
	studentID string,
	periodID int32,
) (*entity.StudentPeriodCredit, error) {
	row, err := r.readQueries.GetStudentPeriodCredit(ctx, sqlc.GetStudentPeriodCreditParams{
		StudentID: studentID,
		PeriodID:  periodID,
	})

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &entity.StudentPeriodCredit{
		StudentID:    row.StudentID,
		PeriodID:     row.PeriodID,
		TotalCredits: row.TotalCredits,
		MaxCredits:   row.MaxCredits,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}

// CreateOrUpdateStudentPeriodCredit ensures aggregate exists
// Upsert operation: insert if not exists, update if exists
func (r *studentPeriodCreditRepository) CreateOrUpdateStudentPeriodCredit(
	ctx context.Context,
	credit *entity.StudentPeriodCredit,
) (*entity.StudentPeriodCredit, error) {
	err := r.writeQueries.CreateOrUpdateStudentPeriodCredit(ctx, sqlc.CreateOrUpdateStudentPeriodCreditParams{
		StudentID:    credit.StudentID,
		PeriodID:     credit.PeriodID,
		TotalCredits: credit.TotalCredits,
		MaxCredits:   credit.MaxCredits,
	})

	if err != nil {
		return nil, err
	}

	// Return the created/updated record
	return r.GetStudentPeriodCredit(ctx, credit.StudentID, credit.PeriodID)
}

// UpdateStudentPeriodCredit atomically updates total_credits
// Must be called within transaction that holds row lock
func (r *studentPeriodCreditRepository) UpdateStudentPeriodCredit(
	ctx context.Context,
	credit *entity.StudentPeriodCredit,
) error {
	err := r.writeQueries.UpdateStudentPeriodCredit(ctx, sqlc.UpdateStudentPeriodCreditParams{
		StudentID:    credit.StudentID,
		PeriodID:     credit.PeriodID,
		TotalCredits: credit.TotalCredits,
	})

	return err
}

// GetStudentCreditsByPeriod fetches credit info for student in period (alias)
func (r *studentPeriodCreditRepository) GetStudentCreditsByPeriod(
	ctx context.Context,
	studentID string,
	periodID int32,
) (*entity.StudentPeriodCredit, error) {
	return r.GetStudentPeriodCredit(ctx, studentID, periodID)
}
