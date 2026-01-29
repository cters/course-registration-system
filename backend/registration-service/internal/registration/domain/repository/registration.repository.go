package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationRepository interface {
	// CreateRegistrationWithTx(ctx context.Context, studentID string, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error)

	// CreateRegistrationWithTxRefactored creates registration with denormalized fields
	// Used in: EnrollRefactored
	// Parameters include: subject_credits (snapshot), subject_id (denormalized), version (optimistic lock)
	CreateRegistrationWithTx(ctx context.Context, registration *entity.Registration) (int32, error)

	CheckUserRegisteredClass(ctx context.Context, studentID string, classId int32) (bool, error)

	UpdateRegistrationStatus(ctx context.Context, registrationID int32, status string) error

	UpdateRegistrationStatusByClassIDAndStudentID(ctx context.Context, classID int32, studentID string, status string) (*entity.Registration, error)

	GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error)

	// GetRegistrationByClassIdAndStudentId fetches registration by class and student
	// Used in: WithdrawRefactored, ChangeClassRefactored
	GetRegistrationByClassIdAndStudentId(ctx context.Context, classID int32, studentID string) (*entity.Registration, error)

	ListRegistrationsByStatus(
		ctx context.Context,
		status string,
		limit, offset int32,
	) ([]*entity.Registration, error)

	ChangeClass(ctx context.Context, courseID int32, studentID string, newCourseID int32) error

	// UpdateRegistrationChangeClass updates registration with optimistic locking
	// Used in: ChangeClassRefactored
	UpdateRegistrationChangeClass(ctx context.Context, request *RegistrationChangeClassRequest) error

	GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error)

	GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error)

	// Get registrations by student ID and period ID
	GetRegistrationsByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error)

	GetSuccessfulRegistrationsClassIdsByStudentId(ctx context.Context, studentID string) ([]int32, error)

	GetSuccessfulRegistrationsByStudentAndSemester(ctx context.Context, studentID string, semesterID int32) ([]*entity.Registration, error)

	RecalculateStudentSemesterCredit(ctx context.Context, studentID string, semesterID int32) error

	GetStudentSemesterTotalCredits(ctx context.Context, studentID string, semesterID int32) (int32, error)

	AtomicIncrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32, studentMaxCredits int32) (int64, error)

	AtomicDecrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32) (int64, error)

	// Registration count methods (atomic operations on go_registration_count table)
	// These ensure atomic increment/decrement of enrollment slots per class
	AtomicIncrementRegistrationCount(ctx context.Context, classID int32, theoryCapacity int32) (int64, error)

	AtomicDecrementRegistrationCount(ctx context.Context, classID int32) (int64, error)

	GetRegistrationCount(ctx context.Context, classID int32) (int32, error)

	GetRegistrationCounts(ctx context.Context, classIDs []int32) (map[int32]int32, error)

	UpsertRegistrationCount(ctx context.Context, classID int32) (int32, error)

	// Executes all enrollment operations in a single ACID transaction:
	//   1. Reserve student credits (increment + check limit)
	//   2. Reserve class slot (increment + check capacity)
	//   3. Create registration record
	// On any failure, entire transaction is rolled back automatically.
	ExecuteEnrollmentTx(ctx context.Context, input *EnrollmentTxInput) (*EnrollmentTxResult, error)

	// Executes all withdraw operations in a single ACID transaction:
	//   1. Release student credits (decrement)
	//   2. Release class slot (decrement)
	//   3. Update registration status to 'withdrawn'
	// On any failure, entire transaction is rolled back automatically.
	ExecuteWithdrawTx(ctx context.Context, input *WithdrawTxInput) error

	ExecuteChangeClassTx(ctx context.Context, input *ChangeClassTxInput) error

}

// EnrollmentTxInput contains all data needed for enrollment transaction
type EnrollmentTxInput struct {
	StudentID        string
	ClassID          int32
	CourseID         int32
	PeriodID         int32
	SemesterID       int32
	SubjectID        string
	SubjectCredits   int32
	MaxCredits       int32  // Student's max allowed credits
	GroupClass       string
	TheoryCapacity   int32  // Class capacity
}

type WithdrawTxInput struct {
	RegistrationID int32
	StudentID      string
	ClassID        int32
	SemesterID     int32
	SubjectCredits int32
}

type ChangeClassTxInput struct {
	RegistrationID    int32
	StudentID         string
	OldClassID        int32
	NewClassID        int32
	OldVersion        int32
	TheoryCapacity  	int32
}

// EnrollmentTxResult contains the result of successful enrollment
type EnrollmentTxResult struct {
	RegistrationID int32
}

// RegistrationChangeClassRequest holds parameters for optimistic locking update
type RegistrationChangeClassRequest struct {
	RegistrationID    int32  // Registration to update
	NewClassID        int32  // New class to enroll in
	NewSubjectCredits int32  // Credit of new subject (snapshot)
	NewSubjectID      string // Subject ID of new class (denormalize)
	OldVersion        int32  // Current version (for optimistic lock check)
	// NewVersion = OldVersion + 1 (auto-incremented by DB)
}
