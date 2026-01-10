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

// DeleteDecisionUseCase handles decision deletion
type DeleteDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewDeleteDecisionUseCase creates a new DeleteDecisionUseCase
func NewDeleteDecisionUseCase(
	unitOfWork port.UnitOfWork,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *DeleteDecisionUseCase {
	return &DeleteDecisionUseCase{
		unitOfWork:   unitOfWork,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute deletes a decision by ID
func (uc *DeleteDecisionUseCase) Execute(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
	// 1. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return NewTransactionError("delete_decision", err)
	}
	defer tx.Rollback()

	// 2. Fetch existing decision
	decision, err := tx.DecisionRepository().FindByID(ctx, cmd.ID)
	if err != nil {
		return NewInternalError("failed to fetch decision", err)
	}
	if decision == nil {
		return NewNotFoundError(fmt.Sprintf("id:%d", cmd.ID))
	}

	// 3. Mark for deletion (raises event)
	if err := decision.Delete(cmd.DeletedBy); err != nil {
		return NewInternalError("failed to mark decision for deletion", err)
	}

	// 4. Delete from repository
	if err := tx.DecisionRepository().Delete(ctx, cmd.ID, cmd.DeletedBy); err != nil {
		return NewInternalError("failed to delete decision", err)
	}

	// 5. Create audit log
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: decision.Name(),
		Action:       "DELETE",
		Actor:        cmd.DeletedBy,
		BeforeHash:   decision.PayloadHash(),
		AfterHash:    "",
		Reason:       "Decision deleted",
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 6. Commit transaction
	if err := tx.Commit(); err != nil {
		return NewTransactionError("delete_decision", err)
	}

	// 7. Post-commit: Invalidate cache
	if err := uc.cacheManager.InvalidateCache(decision.Name()); err != nil {
		uc.logger.Warn("Failed to invalidate cache", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 8. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision deleted successfully",
		zap.String("name", decision.Name()),
		zap.String("deleted_by", cmd.DeletedBy),
	)

	return nil
}

// publishEventsAfterCommit publishes domain events after successful commit
func (uc *DeleteDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
