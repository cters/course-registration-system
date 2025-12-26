package saga

import (
	"context"
	"errors"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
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
}

// EnrollSaga orchestrates the enrollment process with three coordinated steps:
//   1. ReserveCredits: Increment student credits in their semester record
//   2. ReserveClassSlot: Add enrollment to the class (via CourseService RPC)
//   3. CreateRegistration: Insert registration record in the database
//
// If any step fails, all completed steps are rolled back in reverse order.
type EnrollSaga struct {
	logger       *zap.Logger
	regisRepo    repository.RegistrationRepository
	courseClient course.CourseServiceClient

	// Saga steps (will be initialized in NewEnrollSaga)
	reserveCreditsStep    *ReserveCreditsStep
	reserveClassSlotStep  *ReserveClassSlotStep
	createRegistrationStep *CreateRegistrationStep
}

// NewEnrollSaga creates an enrollment saga with all three steps configured.
func NewEnrollSaga(
	logger *zap.Logger,
	regisRepo repository.RegistrationRepository,
	courseClient course.CourseServiceClient,
) *EnrollSaga {
	saga := &EnrollSaga{
		logger:       logger,
		regisRepo:    regisRepo,
		courseClient: courseClient,
	}

	// Initialize saga steps (they will be configured when Execute is called)
	saga.reserveCreditsStep = NewReserveCreditsStep(logger, regisRepo)
	saga.reserveClassSlotStep = NewReserveClassSlotStep(logger, courseClient)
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
// Uses optimistic locking in the database to ensure no lost updates.
// Returns ErrCreditLimitExceeded if credit limit would be exceeded.
func (s *ReserveCreditsStep) Execute(ctx context.Context) (*SagaStepResult, error) {
	s.logger.Info(
		"Attempting to reserve credits",
		zap.String("student_id", s.studentID),
		zap.Int32("semester_id", s.semesterID),
		zap.Int32("class_credits", s.classCredits),
		zap.Int32("max_credits", s.maxCredits),
	)

	// AtomicIncrementStudentCredits uses a WHERE clause to check the limit:
	// UPDATE student_credits SET total_credits = total_credits + ?
	// WHERE student_id = ? AND semester_id = ?
	//   AND total_credits + ? <= max_credits
	// This is atomic and prevents lost updates.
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

	// Credits reserved successfully
	s.logger.Info(
		"Credits reserved successfully",
		zap.String("student_id", s.studentID),
		zap.Int32("credits_added", s.classCredits),
	)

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
	// s.logger.Info(
	// 	"Compensating credit reservation",
	// 	zap.String("step_state", fmt.Sprintf("%+v", state)),
	// )

	creditsAdded := int32(0)
	if v, ok := state["credits_added"]; ok {
		if credits, ok := v.(int32); ok {
			creditsAdded = credits
		}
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

	s.logger.Info(
		"Credit compensation successful",
		zap.String("student_id", s.studentID),
		zap.Int32("credits_reverted", creditsAdded),
	)

	return nil
}

// ════════════════════════════════════════════════════════════════════════════
// STEP 2: ReserveClassSlotStep
// ════════════════════════════════════════════════════════════════════════════

// ReserveClassSlotStep increments the enrollment count in the course service.
// This is a remote call via gRPC.
type ReserveClassSlotStep struct {
	logger   *zap.Logger
	client   course.CourseServiceClient

	// Configured via Configure()
	classID int32
}

// NewReserveClassSlotStep creates a new class slot reservation step.
func NewReserveClassSlotStep(logger *zap.Logger, client course.CourseServiceClient) *ReserveClassSlotStep {
	return &ReserveClassSlotStep{
		logger: logger,
		client: client,
	}
}

// Configure sets the class ID for this step.
func (s *ReserveClassSlotStep) Configure(input *EnrollSagaInput) {
	s.classID = input.ClassID
}

// Name returns the step name for logging.
func (s *ReserveClassSlotStep) Name() string {
	return "ReserveClassSlot"
}

// Execute calls CourseService.UpdateClassAddOneEnrollment to reserve a slot.
// Returns ErrClassFull if the class has no available slots.
func (s *ReserveClassSlotStep) Execute(ctx context.Context) (*SagaStepResult, error) {
	s.logger.Info(
		"Attempting to reserve class slot",
		zap.Int32("class_id", s.classID),
	)

	resp, err := s.client.UpdateClassAddOneEnrollment(ctx, &course.UpdateClassAddOneEnrollmentRequest{
		ClassID: s.classID,
	})

	if err != nil {
		// Check if the error is due to class being full
		// (This depends on how CourseService signals the error)
		s.logger.Error(
			"Failed to reserve class slot",
			zap.Int32("class_id", s.classID),
			zap.Error(err),
		)

		// For now, treat all errors as ErrClassFull (adjust based on actual gRPC error handling)
		// In production, you'd inspect the error details from CourseService
		return &SagaStepResult{
			DidExecute: false,
			Error:      err,
		}, domainerrors.ErrClassFull
	}

	_ = resp // Ensure resp is used

	s.logger.Info(
		"Class slot reserved successfully",
		zap.Int32("class_id", s.classID),
	)

	return &SagaStepResult{
		DidExecute: true,
		State: map[string]interface{}{
			"class_id": s.classID,
		},
	}, nil
}

// Compensate calls CourseService.UpdateClassRemoveOneEnrollment to release the slot.
// Must handle the case where the class may have already been released by another process.
func (s *ReserveClassSlotStep) Compensate(ctx context.Context, state map[string]interface{}) error {
	// s.logger.Info(
	// 	"Compensating class slot reservation",
	// 	zap.String("step_state", fmt.Sprintf("%+v", state)),
	// )

	_, err := s.client.UpdateClassRemoveOneEnrollment(ctx, &course.UpdateClassRemoveOneEnrollmentRequest{
		ClassID: s.classID,
	})

	if err != nil {
		s.logger.Error(
			"Failed to remove enrollment from class during compensation",
			zap.Int32("class_id", s.classID),
			zap.Error(err),
		)
		return err
	}

	s.logger.Info(
		"Class slot compensation successful",
		zap.Int32("class_id", s.classID),
	)

	return nil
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

// Execute inserts a new registration record.
// The database transaction ensures atomicity.
func (s *CreateRegistrationStep) Execute(ctx context.Context) (*SagaStepResult, error) {
	s.logger.Info(
		"Attempting to create registration record",
		zap.String("student_id", s.input.StudentID),
		zap.Int32("class_id", s.input.ClassID),
	)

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

	s.logger.Info(
		"Registration record created successfully",
		zap.String("student_id", s.input.StudentID),
		zap.Int32("registration_id", registrationID),
	)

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
// For now, we mark the registration as cancelled.
func (s *CreateRegistrationStep) Compensate(ctx context.Context, state map[string]interface{}) error {
	// s.logger.Info(
	// 	"Compensating registration creation",
	// 	zap.String("step_state", fmt.Sprintf("%+v", state)),
	// )

	var registrationID int32
	if v, ok := state["registration_id"]; ok {
		if id, ok := v.(int32); ok {
			registrationID = id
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

	s.logger.Info(
		"Registration compensation successful (marked as cancelled)",
		zap.Int32("registration_id", registrationID),
	)

	return nil
}
