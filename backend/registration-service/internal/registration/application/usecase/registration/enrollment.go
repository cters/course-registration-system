package registration

import (
	"context"
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/builder"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	domainEnrollment "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type EnrollmentUsecase struct {
	snapshotBuilder   *builder.EnrollmentSnapshotBuilder
	hardEvaluator enrollment.HardRuleEvaluator
	authClient        authproto.AuthServiceClient
	softRuleEvaluator port.SoftRuleEvaluator 
	conflictService   *schedule.ConflictService
	regisRepo repository.RegistrationRepository
	cacheService      service.CacheService
	asyncExecutor     port.AsyncExecutor
	logger *zap.Logger
	logChan           chan *entity.RegistrationLog
}

func NewEnrollmentUseCase(
	snapshotBuilder *builder.EnrollmentSnapshotBuilder,
	hardEvaluator enrollment.HardRuleEvaluator,
	softEvaluator port.SoftRuleEvaluator,
	cacheService service.CacheService,
	asyncExecutor port.AsyncExecutor,
	regisRepo repository.RegistrationRepository,
	logger *zap.Logger,
	authClient authproto.AuthServiceClient,
	conflictService *schedule.ConflictService,
	logChan           chan *entity.RegistrationLog,
) *EnrollmentUsecase {
	return &EnrollmentUsecase{
		snapshotBuilder: snapshotBuilder,
		hardEvaluator: hardEvaluator,
		softRuleEvaluator: softEvaluator,
		cacheService: cacheService,
		asyncExecutor: asyncExecutor,
		regisRepo: regisRepo,
		logger:       logger,
		authClient: authClient,
		conflictService: conflictService,
		logChan: logChan,
	}
}

// ENROLLMENT FLOW:
// ┌─────────────────────────────────────────────────────────────────────────┐
// │ 1. Build Snapshot (I/O)                                                 │
// │    └── Fetch all data needed for decision making                        │
// │                                                                         │
// │ 2. Evaluate HARD RULES (Pure, Fast, Non-overridable)                   │
// │    ├── checkPrerequisite() - O(1) bitmask check                        │
// │    ├── checkScheduleConflict() - overlap detection                      │
// │    └── FAIL FAST if any hard rule violated                             │
// │                                                                         │
// │ 3. Evaluate SOFT RULES (JDM, Policy-based)                             │
// │    ├── Build DecisionContext                                            │
// │    ├── Call Decision Service (JDM)                                      │
// │    └── Return ALLOW / DENY / ALLOW_WITH_WARNING                        │
// │                                                                         │
// │ 4. Execute Transaction                                         │
// └─────────────────────────────────────────────────────────────────────────┘

func (uc *EnrollmentUsecase) Execute(ctx context.Context, req *dto.RegisterClassReq) error {
	snapshot, err := uc.snapshotBuilder.Build(ctx, req)
	if err != nil { return err }

	hardResult := uc.hardEvaluator.Evaluate(ctx, snapshot, req)
	if !hardResult.Passed { return uc.buildHardRuleError(hardResult) }

	if uc.softRuleEvaluator != nil {
		softResult, err := uc.softRuleEvaluator.EvaluateSoftRules(ctx, snapshot)
		if err != nil {
			uc.logger.Error("Soft rule evaluation failed",
				zap.String("student_id", snapshot.StudentID),
				zap.Error(err),
			)
			softResult = domainEnrollment.NewSoftRuleResultAllow()
		}
		if softResult.IsDenied() {
			return uc.buildSoftRuleError(softResult)
		}
	}

	return uc.executeEnrollmentTx(ctx, snapshot, req)
}

// executeEnrollmentTx performs the actual enrollment using a single DB transaction
func (uc *EnrollmentUsecase) executeEnrollmentTx(ctx context.Context, snapshot *domainEnrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) error {
	// Get period info for transaction input
	periodInfo, err := uc.cacheService.GetPeriodInfo(ctx, req.PeriodId)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get period info: %w", err))
	}

	// Execute enrollment in single ACID transaction
	txInput := &repository.EnrollmentInput{
		StudentID:      req.StudentId,
		ClassID:        req.ClassId,
		CourseID:       req.CourseId,
		PeriodID:       req.PeriodId,
		SemesterID:     periodInfo.SemesterID,
		SubjectID:      snapshot.CourseID,
		SubjectCredits: int32(snapshot.SubjectCredits),
		MaxCredits:     int32(snapshot.MaxAllowedCredits),
		GroupClass:     req.GroupClass,
		TheoryCapacity: int32(snapshot.TheoryCapacity),
	}

	txResult, err := uc.regisRepo.Enroll(ctx, txInput)
	if err != nil {
		uc.logger.Error(
			"Enrollment transaction failed",
			zap.String("student_id", req.StudentId),
			zap.Int32("class_id", req.ClassId),
			zap.Error(err),
		)

		// Map domain errors to HTTP responses
		if errors.Is(err, domainerrors.ErrClassFull) {
			return response.NewConflictError("Class is full or unavailable")
		}

		return response.NewInternalServerError(fmt.Errorf("enrollment failed: %w", err))
	}

	// Success - reserve slot in Redis (fire-and-forget)
	if reserveErr := uc.cacheService.ReserveSlot(ctx, req.ClassId, int32(snapshot.TheoryCapacity)); reserveErr != nil {
		uc.logger.Warn("Failed to reserve slot in cache",
			zap.Int32("class_id", req.ClassId), zap.Error(reserveErr))
	}

	// Async cache invalidation - refresh class facts so next reads get updated enrollment count
	uc.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
		return uc.cacheService.InvalidateClassFact(asyncCtx, req.ClassId)
	})

	// Success - audit log
	select {
	case uc.logChan <- &entity.RegistrationLog{
		RegistrationID: txResult.RegistrationID,
		Action:         fmt.Sprintf("Enroll %s - Class %d, Group %s", snapshot.CourseID, req.ClassId, req.GroupClass),
	}:
	default:
		uc.logger.Warn("Log channel full, dropping log", zap.Int32("registration_id", txResult.RegistrationID))
	}

	return nil
}

// buildHardRuleError converts HardRuleResult to HTTP error response
func (uc *EnrollmentUsecase) buildHardRuleError(result domainEnrollment.HardRuleResult) error {
	if result.Passed {
		return nil
	}

	violation := result.FirstViolation()
	if violation == nil {
		return response.NewConflictError("HARD_RULE_VIOLATION: Unknown violation")
	}

	// Build error message with rule type prefix
	return response.NewConflictError(fmt.Sprintf("%s: %s", violation.Rule, violation.Message))
}

// ============================================================================
// SOFT RULES EVALUATION (JDM)
// ============================================================================
func (uc *EnrollmentUsecase) evaluateSoftRules(ctx context.Context, snapshot *domainEnrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) (domainEnrollment.SoftRuleResult, error) {
	return uc.softRuleEvaluator.EvaluateSoftRules(ctx, snapshot)
}

// buildSoftRuleError converts SoftRuleResult to HTTP error response
func (uc *EnrollmentUsecase) buildSoftRuleError(result domainEnrollment.SoftRuleResult) error {
	if result.IsAllowed() {
		return nil
	}

	message := "POLICY_VIOLATION: Enrollment denied by policy"
	if len(result.Reasons) > 0 {
		message = fmt.Sprintf("POLICY_VIOLATION: %s", result.Reasons[0])
	}

	return response.NewConflictError(message)
}