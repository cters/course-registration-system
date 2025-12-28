package saga

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	"go.uber.org/zap"
)

// EnrollSagaInput holds the input data for the enrollment saga.
type EnrollSagaInput struct {
	StudentID         string
	ClassID           int32
	CourseID          int32
	PeriodID          int32
	SemesterID        int32
	SubjectID         string
	SubjectCredits    int32
	MaxCredits        int32 // Student's max allowed credits per semester
	GroupClass        string
	RegistrationDate  time.Time
	// Class capacity constraints
	TheoryCapacity    int32 // Maximum theory enrollment
	PracticeCapacity  int32 // Maximum practice enrollment (optional)
}

// EnrollSaga orchestrates the enrollment process with three coordinated steps:
//   1. ReserveCredits: Increment student credits in their semester record
//   2. ReserveClassSlot: Atomically increment registration_count in registration service
//   3. CreateRegistration: Insert registration record in the database
//
// If any step fails, all completed steps are rolled back in reverse order.
type EnrollSaga struct {
	logger       *zap.Logger
	regisRepo    repository.RegistrationRepository
	cacheService service.CacheService

	// Saga steps (will be initialized in NewEnrollSaga)
	reserveCreditsStep    *ReserveCreditsStep
	reserveClassSlotStep  *ReserveClassSlotStep
	createRegistrationStep *CreateRegistrationStep
}

// NewEnrollSaga creates an enrollment saga with all three steps configured.
func NewEnrollSaga(
	logger *zap.Logger,
	regisRepo repository.RegistrationRepository,
	cacheService service.CacheService,
) *EnrollSaga {
	saga := &EnrollSaga{
		logger:       logger,
		regisRepo:    regisRepo,
		cacheService: cacheService,
	}

	// Initialize saga steps (they will be configured when Execute is called)
	saga.reserveCreditsStep = NewReserveCreditsStep(logger, regisRepo)
	saga.reserveClassSlotStep = NewReserveClassSlotStep(logger, regisRepo, cacheService)
	saga.createRegistrationStep = NewCreateRegistrationStep(logger, regisRepo)

	return saga
}

// Execute orchestrates the enrollment process.
// Returns the execution result (success/failure, rollback details).
// If successful, the result contains the RegistrationID in the last step's state.
func (es *EnrollSaga) Execute(ctx context.Context, input *EnrollSagaInput) *SagaExecutionResult {
	if input == nil {
		return &SagaExecutionResult{
			Success: false,
			Error:   errors.New("enrollment input is nil"),
		}
	}

	// Configure the saga steps with input data
	es.reserveCreditsStep.Configure(input)
	es.reserveClassSlotStep.Configure(input)
	es.createRegistrationStep.Configure(input)

	// Define the saga with all three steps in order
	sagaDef := NewSagaDefinition(
		es.reserveCreditsStep,
		es.reserveClassSlotStep,
		es.createRegistrationStep,
	)

	// Execute the saga using the orchestrator
	orchestrator := NewSagaOrchestrator(es.logger)
	return orchestrator.Execute(ctx, sagaDef)
}

// ════════════════════════════════════════════════════════════════════════════
// STEP 1: ReserveCreditsStep
// ════════════════════════════════════════════════════════════════════════════

// ReserveCreditsStep atomically increments student credits for the semester.
// If successful, stores the rowsAffected and creditsAdded in state for compensation.
type ReserveCreditsStep struct {
	logger *zap.Logger
	repo   repository.RegistrationRepository

	// Configured via Configure()
	studentID      string
	semesterID     int32
	classCredits   int32
	maxCredits     int32
}

// NewReserveCreditsStep creates a new credit reservation step.
func NewReserveCreditsStep(logger *zap.Logger, repo repository.RegistrationRepository) *ReserveCreditsStep {
	return &ReserveCreditsStep{
		logger: logger,
		repo:   repo,
	}
}

// Configure sets the input data for this step.
func (s *ReserveCreditsStep) Configure(input *EnrollSagaInput) {
	s.studentID = input.StudentID
	s.semesterID = input.SemesterID
	s.classCredits = input.SubjectCredits
	s.maxCredits = input.MaxCredits
}

// Name returns the step name for logging.
func (s *ReserveCreditsStep) Name() string {
	return "ReserveCredits"
}

// Execute atomically increments the student's credits for the semester.
// Returns ErrCreditLimitExceeded if credit limit would be exceeded.
func (s *ReserveCreditsStep) Execute(ctx context.Context) (*SagaStepResult, error) {
	rowsAffected, err := s.repo.AtomicIncrementStudentCredits(
		ctx,
		s.studentID,
		s.semesterID,
		s.classCredits,
		s.maxCredits,
	)

	if err != nil {
		s.logger.Error(
			"Failed to increment student credits",
			zap.String("student_id", s.studentID),
			zap.Error(err),
		)
		return nil, err
	}

	if rowsAffected == 0 {
		// The WHERE clause failed: credit limit would be exceeded
		return &SagaStepResult{
			DidExecute: false,
			Error:      domainerrors.ErrCreditLimitExceeded,
		}, domainerrors.ErrCreditLimitExceeded
	}

	return &SagaStepResult{
		DidExecute: true,
		State: map[string]interface{}{
			"student_id":    s.studentID,
			"semester_id":   s.semesterID,
			"credits_added": s.classCredits,
		},
	}, nil
}

// Compensate decrements the student's credits (reverses the increment).
// Must be idempotent and safe even if the request context is cancelled.
func (s *ReserveCreditsStep) Compensate(ctx context.Context, state map[string]interface{}) error {
	creditsAdded, ok := state["credits_added"].(int32)
	if !ok {
		return fmt.Errorf("invalid state for compensation: missing credits_added")
	}
	if creditsAdded <= 0 {
 	   return fmt.Errorf("invalid credits_added in state: %v", state)
	}

	// Decrement credits (reverses the increment)
	// We don't check rowsAffected here because:
	//   1. It may be idempotent (multiple decrements = same result)
	//   2. We want compensation to succeed even if already decremented
	_, err := s.repo.AtomicDecrementStudentCredits(
		ctx,
		s.studentID,
		s.semesterID,
		creditsAdded,
	)

	if err != nil {
		s.logger.Error(
			"Failed to decrement student credits during compensation",
			zap.String("student_id", s.studentID),
			zap.Error(err),
		)
		return err
	}

	return nil
}

// ════════════════════════════════════════════════════════════════════════════
// STEP 2: ReserveClassSlotStep
// ════════════════════════════════════════════════════════════════════════════

// ReserveClassSlotStep atomically increments the enrollment count for a class in registration service.
// This ensures atomic slot reservation without relying on course-service.
type ReserveClassSlotStep struct {
	logger   *zap.Logger
	repo     repository.RegistrationRepository
	cacheSvc service.CacheService

	// Configured via Configure()
	classID          int32
	theoryCapacity   int32 // Maximum theory enrollment
	practiceCapacity int32 // Maximum practice enrollment
}

// NewReserveClassSlotStep creates a new class slot reservation step.
func NewReserveClassSlotStep(logger *zap.Logger, repo repository.RegistrationRepository, cacheSvc service.CacheService) *ReserveClassSlotStep {
	return &ReserveClassSlotStep{
		logger:   logger,
		repo:     repo,
		cacheSvc: cacheSvc,
	}
}

// Configure sets the class ID and capacity constraints for this step.
func (s *ReserveClassSlotStep) Configure(input *EnrollSagaInput) {
	s.classID = input.ClassID
	s.theoryCapacity = input.TheoryCapacity
	s.practiceCapacity = input.PracticeCapacity
}

// Name returns the step name for logging.
func (s *ReserveClassSlotStep) Name() string {
	return "ReserveClassSlot"
}

// Execute reserves a slot using Redis.
// Returns error if capacity is exceeded.
func (s *ReserveClassSlotStep) Execute(ctx context.Context) (*SagaStepResult, error) {
	// Use Redis for slot reservation (High Performance)
	err := s.cacheSvc.ReserveSlot(ctx, s.classID, s.theoryCapacity)
	if err != nil {
		// If Redis fails (full or error), we stop here.
		// We do NOT fallback to DB increment to avoid lock contention.
		return &SagaStepResult{
			DidExecute: false,
			Error:      err,
		}, err
	}

	// Note: We do NOT update the DB registration_count here synchronously.
	// The DB count will be updated asynchronously or via the CreateRegistration step (if we choose to).
	// For now, we rely on Redis as the gatekeeper.

	return &SagaStepResult{
		DidExecute: true,
		State: map[string]interface{}{
			"class_id": s.classID,
		},
	}, nil
}

// Compensate releases the slot in Redis.
func (s *ReserveClassSlotStep) Compensate(ctx context.Context, state map[string]interface{}) error {
	// Release slot in Redis
	return s.cacheSvc.ReleaseSlot(ctx, s.classID)
}

// ════════════════════════════════════════════════════════════════════════════
// STEP 3: CreateRegistrationStep
// ════════════════════════════════════════════════════════════════════════════

// CreateRegistrationStep inserts a registration record into the database.
type CreateRegistrationStep struct {
	logger *zap.Logger
	repo   repository.RegistrationRepository

	// Configured via Configure()
	input *EnrollSagaInput
}

// NewCreateRegistrationStep creates a new registration creation step.
func NewCreateRegistrationStep(logger *zap.Logger, repo repository.RegistrationRepository) *CreateRegistrationStep {
	return &CreateRegistrationStep{
		logger: logger,
		repo:   repo,
	}
}

// Configure sets the input data for this step.
func (s *CreateRegistrationStep) Configure(input *EnrollSagaInput) {
	s.input = input
}

// Name returns the step name for logging.
func (s *CreateRegistrationStep) Name() string {
	return "CreateRegistration"
}

	// Execute inserts a new registration record and updates the DB registration count.
	// The database transaction ensures atomicity.
	func (s *CreateRegistrationStep) Execute(ctx context.Context) (*SagaStepResult, error) {
		registration := &entity.Registration{
			StudentID:          s.input.StudentID,
			ClassID:            s.input.ClassID,
			PeriodID:           s.input.PeriodID,
			CourseID:           s.input.CourseID,
			GroupClass:         s.input.GroupClass,
			RegistrationStatus: valueobject.StatusApproved,
			RegistrationDate:   s.input.RegistrationDate,
			SubjectID:          s.input.SubjectID,
			SubjectCredits:     s.input.SubjectCredits,
			Version:            0, // Initial version for optimistic locking
		}

		registrationID, err := s.repo.CreateRegistrationWithTx(ctx, registration)
		if err != nil {
			s.logger.Error(
				"Failed to create registration record",
				zap.String("student_id", s.input.StudentID),
				zap.Error(err),
			)
			return nil, err
		}

		// IMPORTANT: Update the database registration count to sync with Redis
		// This ensures go_registration_count table stays in sync with actual registrations
		_, err = s.repo.AtomicIncrementRegistrationCount(ctx, s.input.ClassID, s.input.TheoryCapacity)
		if err != nil {
			s.logger.Error(
				"Failed to increment registration count in DB",
				zap.Int32("class_id", s.input.ClassID),
				zap.Error(err),
			)
			// Log warning but don't fail - registration is already created
			// The count mismatch can be reconciled during off-peak hours
		}

		return &SagaStepResult{
			DidExecute: true,
			State: map[string]interface{}{
				"registration_id": registrationID,
				"student_id":      s.input.StudentID,
				"class_id":        s.input.ClassID,
			},
		}, nil
	}

// Compensate deletes the registration record (if needed).
// In some systems, you might mark it as "cancelled" instead of hard-deleting.
// For now, we mark the registration as cancelled and decrement the registration count.
func (s *CreateRegistrationStep) Compensate(ctx context.Context, state map[string]interface{}) error {
	var registrationID int32
	if v, ok := state["registration_id"]; ok {
		if id, ok := v.(int32); ok {
			registrationID = id
		}
	}

	var classID int32
	if v, ok := state["class_id"]; ok {
		if id, ok := v.(int32); ok {
			classID = id
		}
	}

	// Mark the registration as cancelled instead of deleting it
	// This preserves the audit trail
	err := s.repo.UpdateRegistrationStatus(ctx, registrationID, valueobject.StatusCanceled.String())
	if err != nil {
		s.logger.Error(
			"Failed to cancel registration during compensation",
			zap.Int32("registration_id", registrationID),
			zap.Error(err),
		)
		return err
	}

	// IMPORTANT: Decrement the DB registration count to sync with rollback
	// This reverses the increment done in Execute
	if classID > 0 {
		_, err = s.repo.AtomicDecrementRegistrationCount(ctx, classID)
		if err != nil {
			s.logger.Error(
				"Failed to decrement registration count in DB during compensation",
				zap.Int32("class_id", classID),
				zap.Error(err),
			)
			// Log but don't fail - registration is already cancelled
		}
	}

	return nil
}
