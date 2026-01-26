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

// DeactivateDecisionUseCase handles deactivating (soft-disabling) a decision
// This sets the status to inactive without deleting the decision
type DeactivateDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewDeactivateDecisionUseCase creates a new DeactivateDecisionUseCase
func NewDeactivateDecisionUseCase(
	unitOfWork port.UnitOfWork,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *DeactivateDecisionUseCase {
	return &DeactivateDecisionUseCase{
		unitOfWork:   unitOfWork,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute deactivates a decision (sets status to inactive)
func (uc *DeactivateDecisionUseCase) Execute(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("deactivate_decision", err)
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

	// 3. Check if already inactive (idempotent)
	if !decision.Status().IsActive() {
		uc.logger.Info("Decision already inactive, returning success",
			zap.String("name", decision.Name()),
			zap.Int("id", decision.ID()),
		)
		return dto.NewDecisionResult(decision), nil
	}

	// 4. Deactivate the decision
	if err := decision.Deactivate(cmd.DeactivatedBy); err != nil {
		return nil, NewInternalError("failed to deactivate decision", err)
	}

	// 5. Persist changes
	if err := tx.DecisionRepository().Update(ctx, decision); err != nil {
		return nil, NewInternalError("failed to update decision", err)
	}

	// 6. Create audit log for deactivate action
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: decision.Name(),
		Action:       "DEACTIVATE",
		Actor:        cmd.DeactivatedBy,
		BeforeHash:   decision.PayloadHash(), // Hash unchanged, just status
		AfterHash:    decision.PayloadHash(),
		Reason:       "Decision deactivated",
		Metadata: map[string]interface{}{
			"action_type":    "soft_disable",
			"previous_status": "active",
			"new_status":     "inactive",
		},
		CreatedAt: time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 7. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("deactivate_decision", err)
	}

	// 8. Post-commit: Update cache (invalidate current reference since inactive)
	uc.invalidateCacheAfterCommit(decision)

	// 9. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision deactivated successfully",
		zap.String("name", decision.Name()),
		zap.Int("id", decision.ID()),
	)

	return dto.NewDecisionResult(decision), nil
}

// invalidateCacheAfterCommit invalidates cache after deactivation
func (uc *DeactivateDecisionUseCase) invalidateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
	// Invalidate cache since decision is no longer active
	if err := uc.cacheManager.InvalidateCache(dec.Name()); err != nil {
		uc.logger.Warn("Failed to invalidate cache",
			zap.Error(err),
			zap.String("decision", dec.Name()),
		)
	}
}

// publishEventsAfterCommit publishes domain events after successful commit
func (uc *DeactivateDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
