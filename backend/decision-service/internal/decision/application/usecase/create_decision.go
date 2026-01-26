package usecase

import (
	"context"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	domainDecision "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

// CreateDecisionUseCase handles decision creation
type CreateDecisionUseCase struct {
	unitOfWork   port.UnitOfWork
	validator    domainDecision.DecisionValidator
	cacheManager port.CacheManager
	publisher    port.EventPublisher
	logger       *zap.Logger
}

// NewCreateDecisionUseCase creates a new CreateDecisionUseCase
func NewCreateDecisionUseCase(
	unitOfWork port.UnitOfWork,
	validator domainDecision.DecisionValidator,
	cacheManager port.CacheManager,
	publisher port.EventPublisher,
	logger *zap.Logger,
) *CreateDecisionUseCase {
	return &CreateDecisionUseCase{
		unitOfWork:   unitOfWork,
		validator:    validator,
		cacheManager: cacheManager,
		publisher:    publisher,
		logger:       logger,
	}
}

// Execute creates a new decision definition
func (uc *CreateDecisionUseCase) Execute(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
	// 1. Validate payload using domain service
	validationResult := uc.validator.ValidateForCreate(cmd.Name, cmd.Description, cmd.Payload)
	if !validationResult.IsValid {
		return nil, NewValidationError(validationResult)
	}

	// 2. Begin transaction
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("create_decision", err)
	}
	defer tx.Rollback() // Will be no-op if committed

	// 3. Check if decision already exists
	exists, err := tx.DecisionRepository().ExistsByName(ctx, cmd.Name)
	if err != nil {
		return nil, NewInternalError("failed to check decision existence", err)
	}
	if exists {
		return nil, NewAlreadyExistsError(cmd.Name)
	}

	// 4. Create domain aggregate (key will be auto-generated from name if empty)
	decisionAggregate, err := domainDecision.NewDecisionDefinition(cmd.Name, cmd.Key, cmd.Description, cmd.Payload, cmd.CreatedBy)
	if err != nil {
		return nil, NewInternalError("failed to create decision", err)
	}

	// 5. Persist decision
	if err := tx.DecisionRepository().Save(ctx, decisionAggregate); err != nil {
		return nil, NewInternalError("failed to save decision", err)
	}

	// 6. Create audit log
	auditLog := &domainDecision.DecisionAuditLog{
		DecisionName: cmd.Name,
		Action:       "CREATE",
		Actor:        cmd.CreatedBy,
		BeforeHash:   "",
		AfterHash:    decisionAggregate.PayloadHash(),
		Reason:       "Decision created",
		Metadata:     make(map[string]interface{}),
		CreatedAt:    time.Now().UTC(),
	}
	if err := tx.AuditRepository().Log(ctx, auditLog); err != nil {
		uc.logger.Warn("Failed to save audit log", zap.Error(err), zap.String("decision", cmd.Name))
		// Non-critical, continue
	}

	// 7. Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, NewTransactionError("create_decision", err)
	}

	// 8. Post-commit: Update cache (best effort)
	uc.updateCacheAfterCommit(decisionAggregate)

	// 9. Post-commit: Publish domain events (best effort)
	uc.publishEventsAfterCommit(decisionAggregate.UncommittedEvents())
	decisionAggregate.ClearUncommittedEvents()

	uc.logger.Info("Decision created successfully",
		zap.String("name", decisionAggregate.Name()),
		zap.String("hash", decisionAggregate.PayloadHash()[:8]),
		zap.Int("size", decisionAggregate.PayloadSize()),
	)

	return dto.NewDecisionResult(decisionAggregate), nil
}

// updateCacheAfterCommit updates Redis cache after successful commit
func (uc *CreateDecisionUseCase) updateCacheAfterCommit(dec *domainDecision.DecisionDefinition) {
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
func (uc *CreateDecisionUseCase) publishEventsAfterCommit(events []domainDecision.DomainEvent) {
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
