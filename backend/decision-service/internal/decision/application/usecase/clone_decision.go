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

// CloneDecisionUseCase handles cloning an existing decision
// Creates a new decision with copied definition and a new identity
type CloneDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	validator    domainDecision.DecisionValidator
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewCloneDecisionUseCase creates a new CloneDecisionUseCase
func NewCloneDecisionUseCase(
	unitOfWork port.UnitOfWork,
	validator domainDecision.DecisionValidator,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *CloneDecisionUseCase {
	return &CloneDecisionUseCase{
		unitOfWork:   unitOfWork,
		validator:    validator,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute clones an existing decision
func (uc *CloneDecisionUseCase) Execute(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Validate command
	if cmd.SourceID <= 0 {
		return nil, NewInvalidInputError("source_id", "source decision ID is required")
	}
	if cmd.ClonedBy == "" {
		return nil, NewInvalidInputError("cloned_by", "cloned_by is required")
	}

	// 2. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("clone_decision", err)
	}
	defer tx.Rollback()

	// 3. Get source decision
	sourceDecision, err := tx.DecisionRepository().FindByID(ctx, cmd.SourceID)
	if err != nil {
		return nil, NewNotFoundError(fmt.Sprintf("decision with ID %d", cmd.SourceID))
	}
	if sourceDecision == nil {
		return nil, NewNotFoundError(fmt.Sprintf("decision with ID %d", cmd.SourceID))
	}

	// 4. Determine clone name
	cloneName := cmd.Name
	if cloneName == "" {
		// Generate default clone name
		cloneName = fmt.Sprintf("%s (Copy)", sourceDecision.Name())
	}

	// 5. Check if clone name already exists
	exists, err := tx.DecisionRepository().ExistsByName(ctx, cloneName)
	if err != nil {
		return nil, NewInternalError("failed to check decision name", err)
	}
	if exists {
		return nil, NewAlreadyExistsError(cloneName)
	}

	// 6. Determine description
	cloneDescription := cmd.Description
	if cloneDescription == "" {
		cloneDescription = sourceDecision.Description()
	}

	// 6.1. Determine clone key (auto-generated from name if not provided)
	cloneKey := cmd.Key

	// 7. Validate the cloned payload
	validationResult := uc.validator.ValidateForCreate(cloneName, cloneDescription, sourceDecision.Payload())
	if !validationResult.IsValid {
		return nil, NewValidationError(validationResult)
	}

	// 8. Create new decision aggregate with copied payload
	clonedDecision, err := domainDecision.NewDecisionDefinition(
		cloneName,
		cloneKey, // Will be auto-generated from name if empty
		cloneDescription,
		sourceDecision.Payload(), // Copy the payload
		cmd.ClonedBy,
	)
	if err != nil {
		return nil, NewInternalError("failed to create cloned decision", err)
	}

	// 9. Persist cloned decision
	if err := tx.DecisionRepository().Save(ctx, clonedDecision); err != nil {
		return nil, NewInternalError("failed to save cloned decision", err)
	}

	// 10. Create audit log for both source and clone
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: cloneName,
		Action:       "CLONE",
		Actor:        cmd.ClonedBy,
		BeforeHash:   "",
		AfterHash:    clonedDecision.PayloadHash(),
		Reason:       fmt.Sprintf("Cloned from decision ID %d (%s)", cmd.SourceID, sourceDecision.Name()),
		Metadata: map[string]interface{}{
			"source_id":   cmd.SourceID,
			"source_name": sourceDecision.Name(),
			"source_hash": sourceDecision.PayloadHash(),
		},
		CreatedAt: time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", cloneName))
		// Non-critical, continue
	}

	// 11. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("clone_decision", err)
	}

	// 12. Post-commit: Update cache (best effort)
	uc.updateCacheAfterCommit(clonedDecision)

	// 13. Post-commit: Publish domain events (best effort)
	uc.publishEventsAfterCommit(clonedDecision.UncommittedEvents())
	clonedDecision.ClearUncommittedEvents()

	uc.logger.Info("Decision cloned successfully",
		zap.Int("source_id", cmd.SourceID),
		zap.String("source_name", sourceDecision.Name()),
		zap.String("clone_name", clonedDecision.Name()),
		zap.String("clone_hash", clonedDecision.PayloadHash()[:8]),
	)

	return dto.NewDecisionResult(clonedDecision), nil
}

// updateCacheAfterCommit updates Redis cache after successful commit
func (uc *CloneDecisionUseCase) updateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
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
func (uc *CloneDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
