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

// UpdateDecisionUseCase handles decision updates
type UpdateDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	validator    domainDecision.DecisionValidator
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewUpdateDecisionUseCase creates a new UpdateDecisionUseCase
func NewUpdateDecisionUseCase(
	unitOfWork port.UnitOfWork,
	validator domainDecision.DecisionValidator,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *UpdateDecisionUseCase {
	return &UpdateDecisionUseCase{
		unitOfWork:   unitOfWork,
		validator:    validator,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute updates an existing decision definition
func (uc *UpdateDecisionUseCase) Execute(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Validate payload if provided
	if cmd.Payload != nil {
		validationResult := uc.validator.ValidatePayload(cmd.Payload)
		if !validationResult.IsValid {
			return nil, NewValidationError(validationResult)
		}
	}

	// 2. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("update_decision", err)
	}
	defer tx.Rollback()

	// 3. Fetch existing decision
	decision, err := tx.DecisionRepository().FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, NewInternalError("failed to fetch decision", err)
	}
	if decision == nil {
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", cmd.ID))
	}

	// Capture before state for audit
	beforeHash := decision.PayloadHash()

	// 4. Apply updates to aggregate
	if cmd.Payload != nil {
		if err := decision.UpdatePayload(cmd.Payload, cmd.UpdatedBy); err != nil {
			return nil, NewInternalError("failed to update payload", err)
		}
	}
	if cmd.Description != nil {
		if err := decision.UpdateDescription(*cmd.Description, cmd.UpdatedBy); err != nil {
			return nil, NewInternalError("failed to update description", err)
		}
	}

	// 5. Persist changes
	if err := tx.DecisionRepository().Update(ctx, decision); err != nil {
		return nil, NewInternalError("failed to update decision", err)
	}

	// 6. Create audit log
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: decision.Name(),
		Action:       "UPDATE",
		Actor:        cmd.UpdatedBy,
		BeforeHash:   beforeHash,
		AfterHash:    decision.PayloadHash(),
		Reason:       "Decision updated",
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 7. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("update_decision", err)
	}

	// 8. Post-commit: Update cache
	uc.updateCacheAfterCommit(decision)

	// 9. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision updated successfully",
		zap.String("name", decision.Name()),
		zap.String("old_hash", beforeHash[:8]),
		zap.String("new_hash", decision.PayloadHash()[:8]),
	)

	return dto.NewDecisionResult(decision), nil
}

// updateCacheAfterCommit updates Redis cache after successful commit
func (uc *UpdateDecisionUseCase) updateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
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
func (uc *UpdateDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
