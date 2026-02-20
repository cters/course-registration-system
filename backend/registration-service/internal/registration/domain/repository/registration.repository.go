package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationRepository interface {
	// CreateRegistrationWithTx(ctx context.Context, registration *entity.Registration) (int32, error)
	Save(ctx context.Context, registration *entity.Registration) (int32, error)
	UpdateStatus(ctx context.Context, registrationID int32, status string) error
	UpdateStatusByStudentAndClass(ctx context.Context, classID int32, studentID string, status string) (*entity.Registration, error)
	// Update(ctx context.Context, registration *entity.Registration) error
	Exists(ctx context.Context, studentID string, classId int32) (bool, error)
	// GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error)
	FindByID(ctx context.Context, registrationID int32) (*entity.Registration, error)
	// GetRegistrationByClassIdAndStudentId(ctx context.Context, classID int32, studentID string) (*entity.Registration, error)
	FindByStudentIDAndClassID(ctx context.Context, classID int32, studentID string) (*entity.Registration, error)
	// ListRegistrationsByStatus(ctx context.Context, status string, limit, offset int32) ([]*entity.Registration, error)
	FindByStatus(ctx context.Context, status string, limit, offset int32) ([]*entity.Registration, error)
	FindByPeriodID(ctx context.Context, periodID int32) ([]*entity.Registration, error)
	// GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error)
	FindByStudentID(ctx context.Context, studentID string) ([]*entity.Registration, error)
	// GetSuccessfulRegistrationsClassIdsByStudentId(ctx context.Context, studentID string) ([]int32, error)
	FindEnrolledClassIds(ctx context.Context, studentID string) ([]int32, error)
	// GetSuccessfulRegistrationsByStudentAndSemester(ctx context.Context, studentID string, semesterID int32) ([]*entity.Registration, error)
	FindEnrolledByStudentAndSemester(ctx context.Context, studentID string, semesterID int32) ([]*entity.Registration, error)
	// AtomicIncrementRegistrationCount(ctx context.Context, classID int32, theoryCapacity int32) (int64, error)
	ReserveClassSlot(ctx context.Context, classID int32, theoryCapacity int32) (int64, error)
	// AtomicDecrementRegistrationCount(ctx context.Context, classID int32) (int64, error)
    ReleaseClassSlot(ctx context.Context, classID int32) (int64, error)
	// GetRegistrationCount(ctx context.Context, classID int32) (int32, error)
	CountByClass(ctx context.Context, classID int32) (int32, error)
	// GetRegistrationCounts(ctx context.Context, classIDs []int32) (map[int32]int32, error)
	CountByClasses(ctx context.Context, classIDs []int32) (map[int32]int32, error)
	// UpsertRegistrationCount(ctx context.Context, classID int32) (int32, error)
	SyncClassCount(ctx context.Context, classID int32) (int32, error)
	// RecalculateStudentSemesterCredit(ctx context.Context, studentID string, semesterID int32) error
	RecalculateStudentCredits(ctx context.Context, studentID string, semesterID int32) error
	// GetStudentSemesterTotalCredits(ctx context.Context, studentID string, semesterID int32) (int32, error)
	GetTotalCredits(ctx context.Context, studentID string, semesterID int32) (int32, error)

	UpdateRegistrationChangeClass(ctx context.Context, request *RegistrationChangeClassRequest) error
	// ChangeClass(ctx context.Context, courseID int32, studentID string, newCourseID int32) error
	// Get registrations by student ID and period ID
	FindByStudentIDAndPeriodID(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error)

	// Executes all enrollment operations in a single ACID transaction:
	//   1. Reserve student credits (increment + check limit)
	//   2. Reserve class slot (increment + check capacity)
	//   3. Create registration record
	// On any failure, entire transaction is rolled back automatically.
	// ExecuteEnrollmentTx(ctx context.Context, input *EnrollmentInput) (*EnrollmentTxResult, error)
	Enroll(ctx context.Context, input *EnrollmentInput) (*EnrollmentResult, error)

	// Executes all withdraw operations in a single ACID transaction:
	//   1. Release student credits (decrement)
	//   2. Release class slot (decrement)
	//   3. Update registration status to 'withdrawn'
	// On any failure, entire transaction is rolled back automatically.
	// ExecuteWithdrawTx(ctx context.Context, input *WithdrawTxInput) error
	Withdraw(ctx context.Context, input *WithdrawInput) error
	// ExecuteChangeClassTx(ctx context.Context, input *ChangeClassTxInput) error
	ChangeClass(ctx context.Context, input *ChangeClassInput) error
}

type EnrollmentInput struct {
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

type WithdrawInput struct {
	RegistrationID int32
	StudentID      string
	ClassID        int32
	SemesterID     int32
	SubjectCredits int32
}

type ChangeClassInput struct {
	RegistrationID    int32
	StudentID         string
	OldClassID        int32
	NewClassID        int32
	OldVersion        int32
	TheoryCapacity  	int32
	NewSubjectCredits   int32
	NewSubjectID      string
}

type EnrollmentResult struct {
	RegistrationID int32
}

// RegistrationChangeClassRequest holds parameters for optimistic locking update
type RegistrationChangeClassRequest struct {
	RegistrationID    int32  // Registration to update
	NewClassID        int32  // New class to enroll in
	NewSubjectCredits int32  // Credit of new subject (snapshot)
	NewSubjectID      string // Subject ID of new class (denormalize)
	OldVersion        int32  // Current version (for optimistic lock check)
}
