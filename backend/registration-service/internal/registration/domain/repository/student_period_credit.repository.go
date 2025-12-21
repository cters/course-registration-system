package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

// StudentPeriodCreditRepository handles CRUD operations on Student_Period_Credit aggregate
// Used for denormalized credit tracking and high-concurrency enrollment
type StudentPeriodCreditRepository interface {
	// GetStudentPeriodCreditForUpdate fetches and locks aggregate row for update
	// Returns error if lock timeout (SKIP LOCKED on high contention)
	// Returns nil if row doesn't exist (caller should create)
	GetStudentPeriodCreditForUpdate(
		ctx context.Context,
		studentID string,
		periodID int32,
	) (*entity.StudentPeriodCredit, error)

	// GetStudentPeriodCredit fetches aggregate without lock (read-only)
	// Used for credit validation in read-heavy queries
	GetStudentPeriodCredit(
		ctx context.Context,
		studentID string,
		periodID int32,
	) (*entity.StudentPeriodCredit, error)

	// CreateOrUpdateStudentPeriodCredit ensures aggregate exists
	// Upsert operation: insert if not exists, update if exists
	// Used during first enrollment in period
	CreateOrUpdateStudentPeriodCredit(
		ctx context.Context,
		credit *entity.StudentPeriodCredit,
	) (*entity.StudentPeriodCredit, error)

	// UpdateStudentPeriodCredit atomically updates total_credits
	// Must be called within transaction that holds row lock
	// Returns error if row doesn't exist (should have been locked first)
	UpdateStudentPeriodCredit(
		ctx context.Context,
		credit *entity.StudentPeriodCredit,
	) error

	// GetStudentCreditsByPeriod fetches credit info for student in period
	// Read-only, useful for reporting and validation queries
	GetStudentCreditsByPeriod(
		ctx context.Context,
		studentID string,
		periodID int32,
	) (*entity.StudentPeriodCredit, error)
}
