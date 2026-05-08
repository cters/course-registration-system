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

	// NOTE: Duplicate registration and capacity checks are intentionally omitted here.
	// The ACID transaction in Phase 5 handles both atomically:
	//   - UNIQUE constraint rejects duplicate registrations
	//   - AtomicIncrementRegistrationCount rejects when capacity is full
	// Pre-checking wastes 2 DB round-trips under high load without adding safety.

	// 4b. Schedule conflict check (excluding old class being replaced)
	if err := c.checkChangeClassScheduleConflict(ctx, studentID, reg.PeriodID, classID, changeReq.NewClassID); err != nil {
		return err
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 4b — REDIS SLOT GATE (fast-reject before DB)
	// Reserve a slot in the NEW class via Redis BEFORE touching the DB.
	// If Redis says "full" → 409 immediately (no DB round-trip).
	// If Redis is unavailable → fall through to DB (it has its own capacity check).
	// ════════════════════════════════════════════════════════════════════════
	newSlotReserved := false
	if reserveErr := c.cacheService.ReserveSlot(ctx, changeReq.NewClassID, newClassFacts.TheoryCapacity); reserveErr != nil {
		if errors.Is(reserveErr, service.ErrSlotsFull) {
			return response.NewConflictError("CAPACITY_FULL: new class is full")
		}
		// Redis infrastructure error — proceed to DB as fallback
		c.logger.Warn("Redis slot gate unavailable for ChangeClass, falling through to DB",
			zap.Int32("new_class_id", changeReq.NewClassID), zap.Error(reserveErr))
	} else {
		newSlotReserved = true
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 5 — EXECUTE ATOMIC TRANSACTION (with server-side OCC retry)
	// Under high concurrency, multiple students may trigger version conflicts.
	// Retrying server-side (up to 2 extra attempts) avoids pushing retry
	// burden to the client and reduces perceived latency.
	// ════════════════════════════════════════════════════════════════════════
	const maxRetries = 2
	currentReg := reg
	var txErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		txErr = c.regisRepo.ChangeClass(ctx, &repository.ChangeClassInput{
			RegistrationID: currentReg.RegistrationID,
			OldClassID:     classID,
			NewClassID:     changeReq.NewClassID,
			StudentID:      studentID,
			OldVersion:     currentReg.Version,
			TheoryCapacity: newClassFacts.TheoryCapacity,
		})
		if txErr == nil {
			break
		}
		// Only retry on OCC version conflict
		if !errors.Is(txErr, domainerrors.ErrOptimisticLock) {
			break
		}
		if attempt < maxRetries {
			c.logger.Debug("ChangeClass: OCC version conflict, retrying",
				zap.Int("attempt", attempt+1),
				zap.Int32("registration_id", currentReg.RegistrationID),
			)
			// Re-fetch registration to get latest version
			currentReg, err = c.regisRepo.FindByStudentIDAndClassID(ctx, classID, studentID)
			if err != nil || currentReg == nil {
				txErr = fmt.Errorf("re-fetch after OCC conflict: %w", err)
				break
			}
		}
	}

	if txErr != nil {
		// Compensate: release the new-class slot we reserved in Redis
		if newSlotReserved {
			_ = c.cacheService.ReleaseSlot(ctx, changeReq.NewClassID)
		}

		c.logger.Error("ChangeClass: transaction failed",
			zap.Int32("registration_id", reg.RegistrationID),
			zap.Int32("old_class_id", classID),
			zap.Int32("new_class_id", changeReq.NewClassID),
			zap.Error(txErr),
		)

		if errors.Is(txErr, domainerrors.ErrClassFull) {
			return response.NewConflictError("CAPACITY_FULL: new class is full")
		}
		if errors.Is(txErr, domainerrors.ErrOptimisticLock) {
			return response.NewConflictError("CONCURRENT_MODIFICATION: please retry the operation")
		}

		return response.NewInternalServerError(fmt.Errorf("change class failed: %w", txErr))
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 6 — CACHE SLOT MANAGEMENT (post-commit)
	// DB transaction succeeded: release the OLD class slot in Redis.
	// New class slot was already reserved in Phase 4b.
	// ════════════════════════════════════════════════════════════════════════
	if releaseErr := c.cacheService.ReleaseSlot(ctx, classID); releaseErr != nil {
		c.logger.Warn("Failed to release slot in cache for old class",
			zap.Int32("old_class_id", classID), zap.Error(releaseErr))
	}

	// Update enrolled set synchronously: remove old class, add new class.
	if removeErr := c.cacheService.RemoveEnrolled(ctx, studentID, reg.PeriodID, classID); removeErr != nil {
		c.logger.Warn("Failed to remove old class from enrolled set",
			zap.Int32("old_class_id", classID), zap.Error(removeErr))
	}
	if addErr := c.cacheService.AddEnrolled(ctx, studentID, reg.PeriodID, changeReq.NewClassID); addErr != nil {
		c.logger.Warn("Failed to add new class to enrolled set",
			zap.Int32("new_class_id", changeReq.NewClassID), zap.Error(addErr))
	}

	// Write-through: swap old classID for new classID in registration cache.
	c.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
		// Read current list, update the classID of the changed entry, write back.
		regs, fetchErr := c.cacheService.GetStudentRegistrations(asyncCtx, studentID, reg.PeriodID)
		if fetchErr == nil {
			for _, r := range regs {
				if r.ClassID == classID {
					r.ClassID = changeReq.NewClassID
					break
				}
			}
			_ = c.cacheService.WriteStudentRegistrations(asyncCtx, studentID, reg.PeriodID, regs)
		} else {
			_ = c.cacheService.InvalidateStudentRegistrations(asyncCtx, studentID, reg.PeriodID)
		}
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
		c.logger.Debug("Log channel full, dropping change class log",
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
		// FAIL-CLOSED: Schedule data is unavailable (gRPC to course-service failed).
		// We reject the change because the DB has no schedule constraints —
		// allowing it through could result in overlapping classes with no
		// automatic mechanism to detect or fix the conflict.
		c.logger.Error("ChangeClass: schedule conflict check BLOCKED — bitset provider unavailable",
			zap.String("student_id", studentID),
			zap.Int32("old_class_id", oldClassID),
			zap.Int32("new_class_id", newClassID),
			zap.Error(err),
		)
		return response.NewServiceUnavailableError(
			"Schedule conflict check temporarily unavailable, please retry",
		)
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
