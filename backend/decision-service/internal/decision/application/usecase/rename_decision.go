package usecase

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	domainDecision "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

// RenameDecisionUseCase handles renaming a decision's name
type RenameDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewRenameDecisionUseCase creates a new RenameDecisionUseCase
func NewRenameDecisionUseCase(
	unitOfWork port.UnitOfWork,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *RenameDecisionUseCase {
	return &RenameDecisionUseCase{
		unitOfWork:   unitOfWork,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute renames a decision's name
func (uc *RenameDecisionUseCase) Execute(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("rename_decision", err)
	}
	defer tx.Rollback()

	// 2. Fetch existing decision
	decision, err := tx.DecisionRepository().FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, NewInternalError("failed to fetch decision", err)
	}
	if decision == nil {
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", cmd.ID))
	}

	// 3. Store old name for audit
	oldName := decision.Name()

	// 4. Update the name using domain method
	if err := decision.UpdateName(cmd.Name, cmd.EditedBy); err != nil {
		return nil, NewInternalError("failed to update decision name", err)
	}

	// 5. Persist changes
	if err := tx.DecisionRepository().Update(ctx, decision); err != nil {
		return nil, NewInternalError("failed to update decision", err)
	}

	// 6. Create audit log for name rename
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: cmd.Name,
		Action:       "NAME_RENAMED",
		Actor:        cmd.EditedBy,
		BeforeHash:   decision.PayloadHash(),
		AfterHash:    decision.PayloadHash(),
		Reason:       fmt.Sprintf("Updated name from '%s' to '%s'", oldName, cmd.Name),
		Metadata: map[string]interface{}{
			"old_name": oldName,
			"new_name": cmd.Name,
		},
		CreatedAt: time.Now().UTC(),
	}

	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 7. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("edit_name", err)
	}

	// 8. Post-commit: Update cache
	uc.invalidateCacheAfterCommit(decision)

	// 9. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision name edited successfully",
		zap.String("old_name", oldName),
		zap.String("new_name", cmd.Name),
		zap.Int("id", cmd.ID),
	)

	return dto.NewDecisionResult(decision), nil
}

// invalidateCacheAfterCommit invalidates cache after name edit
func (uc *RenameDecisionUseCase) invalidateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
	// Invalidate cache for old and new name references
	if err := uc.cacheManager.InvalidateCache(dec.Name()); err != nil {
		uc.logger.Warn("Failed to invalidate cache",
			zap.Error(err),
			zap.String("decision", dec.Name()),
		)
	}
}

// publishEventsAfterCommit publishes domain events after successful commit
func (uc *RenameDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
	if len(events) == 0 {
		return
	}

	if err := uc.publisher.PublishBatch(events); err != nil {
		uc.logger.Warn("Failed to publish domain events",
			zap.Error(err),
			zap.Int("event_count", len(events)),
		)
	}
}

