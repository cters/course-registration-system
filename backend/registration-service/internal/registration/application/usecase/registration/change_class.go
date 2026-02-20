package registration

import (
	"context"
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type ChangeClassUsecase struct {
	cacheService   service.CacheService
	asyncExecutor  port.AsyncExecutor
	logger         *zap.Logger
	regisRepo      repository.RegistrationRepository
	logChan        chan *entity.RegistrationLog
	bitsetProvider port.ScheduleBitsetProvider
}

func NewChangeClassUsecase(
	regisRepo repository.RegistrationRepository,
	cacheService service.CacheService,
	asyncExecutor port.AsyncExecutor,
	logger *zap.Logger,
	logChan chan *entity.RegistrationLog,
	bitsetProvider port.ScheduleBitsetProvider,
) *ChangeClassUsecase {
	return &ChangeClassUsecase{
		regisRepo:      regisRepo,
		cacheService:   cacheService,
		asyncExecutor:  asyncExecutor,
		logger:         logger,
		logChan:        logChan,
		bitsetProvider: bitsetProvider,
	}
}

func (c *ChangeClassUsecase) Execute(ctx context.Context, classID int32, studentID string, changeReq *dto.ChangeClassReq) error {
	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1 — INPUT VALIDATION
	// ════════════════════════════════════════════════════════════════════════
	if classID == 0 || studentID == "" || changeReq == nil {
		return response.NewValidationError("class_id, student_id and payload are required")
	}

	// Idempotency check - no-op if same class
	if classID == changeReq.NewClassID {
		c.logger.Debug("ChangeClass: same class, no-op",
			zap.Int32("class_id", classID),
			zap.String("student_id", studentID),
		)
		return nil
	}

	// c.logger.Debug("ChangeClass: starting",
	// 	zap.Int32("old_class_id", classID),
	// 	zap.Int32("new_class_id", changeReq.NewClassID),
	// 	zap.String("student_id", studentID),
	// )

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2 — FETCH CURRENT REGISTRATION
	// ════════════════════════════════════════════════════════════════════════
	reg, err := c.regisRepo.FindByStudentIDAndClassID(ctx, classID, studentID)
	if err != nil {
		c.logger.Error("ChangeClass: failed to get registration",
			zap.Int32("class_id", classID),
			zap.String("student_id", studentID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("get registration: %w", err))
	}
	if reg == nil {
		return response.NewNotFoundError("registration")
	}
	if reg.RegistrationStatus != valueobject.StatusApproved {
		return response.NewConflictError("can only change class with approved status")
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 3 — FETCH NEW CLASS FACTS (via CacheService, backed by gRPC)
	// ════════════════════════════════════════════════════════════════════════
	newClassFacts, err := c.cacheService.GetClassFact(ctx, changeReq.NewClassID)
	if err != nil {
		c.logger.Error("ChangeClass: failed to get new class facts",
			zap.Int32("new_class_id", changeReq.NewClassID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("get new class facts: %w", err))
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 4 — BUSINESS RULES VALIDATION
	// ════════════════════════════════════════════════════════════════════════

	// 4a. Same subject check - can only change to another class of the same subject
	if reg.SubjectID != newClassFacts.SubjectID {
		c.logger.Warn("ChangeClass: subject mismatch",
			zap.String("old_subject", reg.SubjectID),
			zap.String("new_subject", newClassFacts.SubjectID),
		)
		return response.NewConflictError(fmt.Sprintf(
			"SUBJECT_MISMATCH: can only change to a class of the same subject (current: %s, new: %s)",
			reg.SubjectID, newClassFacts.SubjectID,
		))
	}

	// 4b. Not already registered for new class
	alreadyRegistered, err := c.regisRepo.Exists(ctx, studentID, changeReq.NewClassID)
	if err != nil {
		c.logger.Error("ChangeClass: failed to check existing registration",
			zap.Int32("new_class_id", changeReq.NewClassID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("check new class: %w", err))
	}
	if alreadyRegistered {
		return response.NewConflictError("already registered for new class")
	}

	// 4c. Capacity check (preliminary - atomic check in transaction)
	// TheoryCapacity is TOTAL capacity from course-service, need to compare with current enrollment
	currentEnrollment, err := c.regisRepo.CountByClass(ctx, changeReq.NewClassID)
	if err != nil {
		c.logger.Warn("ChangeClass: failed to get enrollment count, will rely on atomic check in transaction",
			zap.Int32("new_class_id", changeReq.NewClassID),
			zap.Error(err),
		)
		// Graceful degradation - continue with transaction-level atomic check
	} else if currentEnrollment >= newClassFacts.TheoryCapacity {
		return response.NewConflictError("CAPACITY_FULL: new class is full")
	}

	// 4d. Schedule conflict check (excluding old class being replaced)
	if err := c.checkChangeClassScheduleConflict(ctx, studentID, reg.PeriodID, classID, changeReq.NewClassID); err != nil {
		return err
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 5 — EXECUTE ATOMIC TRANSACTION
	// ════════════════════════════════════════════════════════════════════════
	err = c.regisRepo.ChangeClass(ctx, &repository.ChangeClassInput{
		RegistrationID: reg.RegistrationID,
		OldClassID:     classID,
		NewClassID:     changeReq.NewClassID,
		StudentID:      studentID,
		OldVersion:     reg.Version,
		TheoryCapacity: newClassFacts.TheoryCapacity,
	})
	if err != nil {
		c.logger.Error("ChangeClass: transaction failed",
			zap.Int32("registration_id", reg.RegistrationID),
			zap.Int32("old_class_id", classID),
			zap.Int32("new_class_id", changeReq.NewClassID),
			zap.Error(err),
		)

		// Map domain errors to HTTP responses
		if errors.Is(err, domainerrors.ErrClassFull) {
			return response.NewConflictError("CAPACITY_FULL: new class is full")
		}
		if errors.Is(err, domainerrors.ErrOptimisticLock) {
			return response.NewConflictError("CONCURRENT_MODIFICATION: please retry the operation")
		}

		return response.NewInternalServerError(fmt.Errorf("change class failed: %w", err))
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 6 — CACHE SLOT MANAGEMENT (Non-blocking)
	// ════════════════════════════════════════════════════════════════════════
	// Release old class slot in Redis
	if releaseErr := c.cacheService.ReleaseSlot(ctx, classID); releaseErr != nil {
		c.logger.Warn("Failed to release slot in cache for old class",
			zap.Int32("old_class_id", classID), zap.Error(releaseErr))
	}
	// Reserve new class slot in Redis
	if reserveErr := c.cacheService.ReserveSlot(ctx, changeReq.NewClassID, newClassFacts.TheoryCapacity); reserveErr != nil {
		c.logger.Warn("Failed to reserve slot in cache for new class",
			zap.Int32("new_class_id", changeReq.NewClassID), zap.Error(reserveErr))
	}

	// Async cache invalidation - refresh class facts for both old and new class
	c.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
		_ = c.cacheService.InvalidateClassFact(asyncCtx, classID)
		return c.cacheService.InvalidateClassFact(asyncCtx, changeReq.NewClassID)
	})

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 7 — AUDIT LOG (Non-blocking)
	// ════════════════════════════════════════════════════════════════════════
	select {
	case c.logChan <- &entity.RegistrationLog{
		RegistrationID: reg.RegistrationID,
		Action:         fmt.Sprintf("ChangeClass %s: %d -> %d (subject: %s)", studentID, classID, changeReq.NewClassID, reg.SubjectID),
	}:
	default:
		c.logger.Warn("Log channel full, dropping change class log",
			zap.Int32("registration_id", reg.RegistrationID),
		)
	}

	// c.logger.Info("ChangeClass: success",
	// 	zap.Int32("registration_id", reg.RegistrationID),
	// 	zap.Int32("old_class_id", classID),
	// 	zap.Int32("new_class_id", changeReq.NewClassID),
	// 	zap.String("student_id", studentID),
	// )

	return nil
}

func (c *ChangeClassUsecase) checkChangeClassScheduleConflict(ctx context.Context, studentID string, periodID int32, oldClassID int32, newClassID int32) error {
	// Skip if bitset provider is not configured
	if c.bitsetProvider == nil {
		c.logger.Debug("ChangeClass: bitset provider not configured, skipping schedule check")
		return nil
	}

	// Get existing registrations for the student in this period
	existingRegs, err := c.regisRepo.FindByStudentIDAndPeriodID(ctx, studentID, periodID)
	if err != nil {
		c.logger.Error("ChangeClass: failed to get existing registrations",
			zap.String("student_id", studentID),
			zap.Int32("period_id", periodID),
			zap.Error(err),
		)
		return response.NewInternalServerError(fmt.Errorf("get existing registrations: %w", err))
	}

	// Build list of existing class IDs (including old class - will be excluded by policy)
	existingClassIDs := make([]int32, 0, len(existingRegs))
	for _, reg := range existingRegs {
		existingClassIDs = append(existingClassIDs, reg.ClassID)
	}

	// No other registrations besides old class = no conflict possible
	if len(existingClassIDs) <= 1 {
		return nil
	}

	// 1. Collect all class IDs we need bitsets for (existing + new candidate)
	allClassIDs := make([]int32, 0, len(existingClassIDs)+1)
	allClassIDs = append(allClassIDs, existingClassIDs...)
	allClassIDs = append(allClassIDs, newClassID)

	// 2. Fetch bitsets via infrastructure provider (gRPC + cache)
	bitsetsMap, err := c.bitsetProvider.GetBitSetByClassIDs(ctx, allClassIDs)
	if err != nil {
		c.logger.Warn("ChangeClass: failed to get schedule bitsets, assuming no conflict",
			zap.Int32("new_class_id", newClassID),
			zap.Error(err),
		)
		// Graceful degradation - allow if check fails
		return nil
	}

	// 3. Build existing bitsets slice from map
	var existingBitsets []*schedule.ScheduleBitset
	for _, id := range existingClassIDs {
		if bitset, ok := bitsetsMap[id]; ok {
			existingBitsets = append(existingBitsets, bitset)
		}
	}

	// 4. Build candidate bitsets slice (new class)
	candidateBitsets := make([]*schedule.ScheduleBitset, 0, 1)
	if bitset, ok := bitsetsMap[newClassID]; ok && bitset != nil {
		candidateBitsets = append(candidateBitsets, bitset)
	}

	// 5. Use ScheduleConflictPolicy with ExcludeClassID to skip old class
	policy := schedule.NewScheduleConflictPolicy().
		WithExistingSchedules(existingBitsets).
		WithCandidateSchedules(candidateBitsets).
		WithExcludeClassID(oldClassID)

	if !policy.HasConflict() {
		return nil
	}

	detail := policy.GetConflictDetail()
	if detail == nil {
		return response.NewConflictError(
			fmt.Sprintf("SCHEDULE_CONFLICT: New class %d has schedule conflict", newClassID),
		)
	}

	conflictMsg := fmt.Sprintf(
		"SCHEDULE_CONFLICT: New class %d conflicts with existing class %d",
		detail.CandidateClassID, detail.ConflictClassID,
	)

	return response.NewConflictError(conflictMsg)
}
