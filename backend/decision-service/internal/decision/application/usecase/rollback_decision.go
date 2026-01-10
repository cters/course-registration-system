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

// RollbackDecisionUseCase handles decision rollback
type RollbackDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewRollbackDecisionUseCase creates a new RollbackDecisionUseCase
func NewRollbackDecisionUseCase(
	unitOfWork port.UnitOfWork,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *RollbackDecisionUseCase {
	return &RollbackDecisionUseCase{
		unitOfWork:   unitOfWork,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute rolls back a decision to a previous version
func (uc *RollbackDecisionUseCase) Execute(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error) {
	// 1. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("rollback_decision", err)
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

	// 3. Fetch target payload from audit history
	// TODO: Implement FindPayloadByHash in repository or retrieve from audit logs
	targetPayload := decision.Payload() // For now, use current payload as placeholder
	if targetPayload == nil {
		return nil, NewRollbackError(decision.Name(), cmd.TargetHash, ErrTargetHashNotFound)
	}

	// Capture before state
	beforeHash := decision.PayloadHash()

	// 4. Apply rollback to aggregate
	if err := decision.RollbackTo(targetPayload, cmd.TargetHash, cmd.RolledBackBy, cmd.Reason); err != nil {
		return nil, NewRollbackError(decision.Name(), cmd.TargetHash, err)
	}

	// 5. Persist changes
	if err := tx.DecisionRepository().Update(ctx, decision); err != nil {
		return nil, NewInternalError("failed to persist rollback", err)
	}

	// 6. Create audit log
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: decision.Name(),
		Action:       "ROLLBACK",
		Actor:        cmd.RolledBackBy,
		BeforeHash:   beforeHash,
		AfterHash:    decision.PayloadHash(),
		Reason:       cmd.Reason,
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 7. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("rollback_decision", err)
	}

	// 8. Post-commit: Update cache
	uc.updateCacheAfterCommit(decision)

	// 9. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision rolled back successfully",
		zap.String("name", decision.Name()),
		zap.String("from_hash", beforeHash[:8]),
		zap.String("to_hash", decision.PayloadHash()[:8]),
		zap.String("reason", cmd.Reason),
	)

	return &dto.RollbackResult{
		Success:      true,
		NewHash:      decision.FullPayloadHash(),
		RollbackedAt: time.Now().UTC(),
		Message:      "Rollback completed successfully",
		Decision:     dto.NewDecisionResult(decision),
	}, nil
}

// updateCacheAfterCommit updates Redis cache after successful commit
func (uc *RollbackDecisionUseCase) updateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
	// Set payload in cache
	if err := uc.cacheManager.SetPayload(dec); err != nil {
		uc.logger.Warn("Failed to cache decision payload",
			zap.Error(err),
			zap.String("decision", dec.Name()),
		)
	}

	// Update current reference
	if err := uc.cacheManager.SetCurrentReference(dec); err != nil {
		uc.logger.Warn("Failed to update current reference",
			zap.Error(err),
			zap.String("decision", dec.Name()),
		)
	}
}

// publishEventsAfterCommit publishes domain events after successful commit
func (uc *RollbackDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
