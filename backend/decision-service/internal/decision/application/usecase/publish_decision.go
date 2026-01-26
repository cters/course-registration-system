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

// PublishDecisionUseCase handles atomic save and publish of a decision
// This combines saving the payload and setting status to active in one transaction
type PublishDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	validator    domainDecision.DecisionValidator
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewPublishDecisionUseCase creates a new PublishDecisionUseCase
func NewPublishDecisionUseCase(
	unitOfWork port.UnitOfWork,
	validator domainDecision.DecisionValidator,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *PublishDecisionUseCase {
	return &PublishDecisionUseCase{
		unitOfWork:   unitOfWork,
		validator:    validator,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute atomically saves and publishes a decision
func (uc *PublishDecisionUseCase) Execute(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Validate payload
	validationResult := uc.validator.ValidatePayload(cmd.Payload)
	if !validationResult.IsValid {
		return nil, NewValidationError(validationResult)
	}

	// 2. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("publish_decision", err)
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
	// Update payload
	if err := decision.UpdatePayload(cmd.Payload, cmd.PublishedBy); err != nil {
		return nil, NewInternalError("failed to update payload", err)
	}

	// Update description if provided
	if cmd.Description != nil {
		if err := decision.UpdateDescription(*cmd.Description, cmd.PublishedBy); err != nil {
			return nil, NewInternalError("failed to update description", err)
		}
	}

	// 5. Activate (set status to active)
	if err := decision.Activate(cmd.PublishedBy); err != nil {
		return nil, NewInternalError("failed to activate decision", err)
	}

	// 6. Persist changes
	if err := tx.DecisionRepository().Update(ctx, decision); err != nil {
		return nil, NewInternalError("failed to update decision", err)
	}

	// 7. Create audit log for publish action
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: decision.Name(),
		Action:       "PUBLISH",
		Actor:        cmd.PublishedBy,
		BeforeHash:   beforeHash,
		AfterHash:    decision.PayloadHash(),
		Reason:       "Decision published",
		Metadata: map[string]interface{}{
			"action_type": "save_and_publish",
		},
		CreatedAt: time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", decision.Name()))
	}

	// 8. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("publish_decision", err)
	}

	// 9. Post-commit: Update cache
	uc.updateCacheAfterCommit(decision)

	// 10. Post-commit: Publish domain events
	uc.publishEventsAfterCommit(decision.UncommittedEvents())
	decision.ClearUncommittedEvents()

	uc.logger.Info("Decision published successfully",
		zap.String("name", decision.Name()),
		zap.Int("id", decision.ID()),
		zap.String("old_hash", beforeHash[:8]),
		zap.String("new_hash", decision.PayloadHash()[:8]),
	)

	return dto.NewDecisionResult(decision), nil
}

// updateCacheAfterCommit updates Redis cache after successful commit
func (uc *PublishDecisionUseCase) updateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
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
func (uc *PublishDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
