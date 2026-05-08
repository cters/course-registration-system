package registration

import (
	"context"
	"errors"
	"fmt"

	"time"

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
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"

	"github.com/sony/gobreaker/v2"
)

type EnrollmentUsecase struct {
	snapshotBuilder   *builder.EnrollmentSnapshotBuilder
	hardEvaluator     enrollment.HardRuleEvaluator
	authClient        authproto.AuthServiceClient
	softRuleEvaluator port.SoftRuleEvaluator
	conflictService   *schedule.ConflictService
	regisRepo         repository.RegistrationRepository
	cacheService      service.CacheService
	asyncExecutor     port.AsyncExecutor
	logger            *zap.Logger
	logChan           chan *entity.RegistrationLog
	redisBreaker      *gobreaker.CircuitBreaker[any]
}

const (
	enrollmentPrecheckTimeout = 12 * time.Second
	enrollmentPeriodTimeout   = 5 * time.Second
	enrollmentTxTimeout       = 30 * time.Second
	slotCompensateTimeout     = 2 * time.Second
)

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
	logChan chan *entity.RegistrationLog,
) *EnrollmentUsecase {

	cbSettings := gobreaker.Settings{
		Name:        "redis-slot-gate-breaker",
		MaxRequests: 10,
		Interval:    10 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 20 && failureRatio >= 0.3 // Trip if >30% fail in 20 requests
		},
	}
	cb := gobreaker.NewCircuitBreaker[any](cbSettings)

	return &EnrollmentUsecase{
		snapshotBuilder:   snapshotBuilder,
		hardEvaluator:     hardEvaluator,
		softRuleEvaluator: softEvaluator,
		cacheService:      cacheService,
		asyncExecutor:     asyncExecutor,
		regisRepo:         regisRepo,
		logger:            logger,
		authClient:        authClient,
		conflictService:   conflictService,
		logChan:           logChan,
		redisBreaker:      cb,
	}
}

func (uc *EnrollmentUsecase) Execute(ctx context.Context, req *dto.RegisterClassReq) error {
	precheckCtx, cancelPrecheck := context.WithTimeout(ctx, enrollmentPrecheckTimeout)
	defer cancelPrecheck()

	snapshot, err := uc.snapshotBuilder.Build(precheckCtx, req)
	if err != nil {
		return err
	}

	hardResult := uc.hardEvaluator.Evaluate(precheckCtx, snapshot, req)
	if !hardResult.Passed {
		return uc.buildHardRuleError(hardResult)
	}

	if uc.softRuleEvaluator != nil {
		softResult, err := uc.softRuleEvaluator.EvaluateSoftRules(precheckCtx, snapshot)
		if err != nil {
			uc.logger.Error("Soft rule evaluation failed — fail-closed",
				zap.String("student_id", snapshot.StudentID),
				zap.Error(err),
			)
			return response.NewServiceUnavailableError(
				"Enrollment policy evaluation is temporarily unavailable, please retry",
			)
		}
		if softResult.IsDenied() {
			return uc.buildSoftRuleError(softResult)
		}
	}

	return uc.executeEnrollmentTx(ctx, snapshot, req)
}

// executeEnrollmentTx performs the actual enrollment.
// Flow: Redis gate (fast reject) → DB transaction → compensate on failure.
func (uc *EnrollmentUsecase) executeEnrollmentTx(ctx context.Context, snapshot *domainEnrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) error {
	// ── PHASE A: Redis Slot Gate ──────────────────────────────────────────
	// Try to reserve a slot in Redis BEFORE touching the DB.
	// If Redis says "full" → reject immediately with 409 (no DB round-trip).
	// If Redis is unavailable → fall through to DB or block via DB Circuit Breaker.

	var reserveErr error
	_, cbErr := uc.redisBreaker.Execute(func() (any, error) {
		err := uc.cacheService.ReserveSlot(ctx, req.ClassId, int32(snapshot.TheoryCapacity))
		if err != nil {
			if errors.Is(err, service.ErrSlotsFull) {
				reserveErr = err
				return nil, nil // not an infrastructure failure
			}
			reserveErr = err
			return nil, err // counts as a circuit breaker failure
		}
		return nil, nil
	})

	slotReserved := false
	if cbErr != nil {
		if errors.Is(cbErr, gobreaker.ErrOpenState) || errors.Is(cbErr, gobreaker.ErrTooManyRequests) {
			uc.logger.Warn("Redis slot gate circuit breaker OPEN, rejecting request immediately", zap.Int32("class_id", req.ClassId))
			return response.NewServiceUnavailableError("Registration queue is currently overloaded. Please try again later.")
		}
		// If circuit is still tracking but threw error, fall over cleanly
		uc.logger.Warn("Redis slot gate unavailable, falling through to DB",
			zap.Int32("class_id", req.ClassId), zap.Error(cbErr))
	} else if reserveErr != nil {
		if errors.Is(reserveErr, service.ErrSlotsFull) {
			return response.NewConflictError("CAPACITY_FULL: class is full")
		}
	} else {
		slotReserved = true
	}

	// ── PHASE B: DB Transaction ──────────────────────────────────────────
	// Get period info for transaction input
	periodCtx, cancelPeriod := context.WithTimeout(ctx, enrollmentPeriodTimeout)
	periodInfo, err := uc.cacheService.GetPeriodInfo(periodCtx, req.PeriodId)
	cancelPeriod()
	if err != nil {
		// Compensate: release the slot we just reserved
		if slotReserved {
			uc.releaseReservedSlot(req.ClassId)
		}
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

	txCtx, cancelTx := context.WithTimeout(ctx, enrollmentTxTimeout)
	txResult, err := uc.regisRepo.Enroll(txCtx, txInput)
	cancelTx()
	if err != nil {
		// Compensate: release the slot we just reserved
		if slotReserved {
			uc.releaseReservedSlot(req.ClassId)
		}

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

	// ── PHASE C: Post-commit (non-blocking) ──────────────────────────────
	// Write-through: build updated list from in-memory snapshot + new registration.
	// Avoids invalidating (which causes the next enroll to miss cache and hit DB).
	uc.asyncExecutor.Do(context.Background(), func(asyncCtx context.Context) error {
		newReg := &entity.Registration{
			RegistrationID:     txResult.RegistrationID,
			ClassID:            txInput.ClassID,
			StudentID:          txInput.StudentID,
			PeriodID:           txInput.PeriodID,
			CourseID:           txInput.CourseID,
			GroupClass:         txInput.GroupClass,
			SubjectCredits:     txInput.SubjectCredits,
			SubjectID:          txInput.SubjectID,
			SemesterID:         txInput.SemesterID,
			RegistrationDate:   req.RegistrationDate,
			RegistrationStatus: valueobject.StatusApproved,
			Version:            1,
		}
		updatedRegs := make([]*entity.Registration, 0, len(snapshot.ExistingRegistrations)+1)
		updatedRegs = append(updatedRegs, snapshot.ExistingRegistrations...)
		updatedRegs = append(updatedRegs, newReg)
		_ = uc.cacheService.WriteStudentRegistrations(asyncCtx, req.StudentId, req.PeriodId, updatedRegs)
		return uc.cacheService.InvalidateClassFact(asyncCtx, req.ClassId)
	})

	// Success - audit log
	select {
	case uc.logChan <- &entity.RegistrationLog{
		RegistrationID: txResult.RegistrationID,
		Action:         fmt.Sprintf("Enroll %s - Class %d, Group %s", snapshot.CourseID, req.ClassId, req.GroupClass),
	}:
	default:
		uc.logger.Debug("Log channel full, dropping log", zap.Int32("registration_id", txResult.RegistrationID))
	}

	return nil
}

func (uc *EnrollmentUsecase) releaseReservedSlot(classID int32) {
	releaseCtx, cancel := context.WithTimeout(context.Background(), slotCompensateTimeout)
	defer cancel()
	_ = uc.cacheService.ReleaseSlot(releaseCtx, classID)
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
