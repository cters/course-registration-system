package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	domainDecision "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// ============================================================================
// Concrete Application Service (No Interface)
// ============================================================================

// DecisionApplicationService is a CONCRETE service that orchestrates use cases.
// In Clean Architecture, this is the APPLICATION SERVICE layer.
// No interface needed - this is the implementation presentation layer depends on.
type DecisionApplicationService struct {
	// Use cases (one per business operation)
	createDecision      *usecase.CreateDecisionUseCase
	updateDecision      *usecase.UpdateDecisionUseCase
	validateDecision    *usecase.ValidateDecisionUseCase
	deleteDecision      *usecase.DeleteDecisionUseCase
	getDecision         *usecase.GetDecisionUseCase
	listDecisions       *usecase.ListDecisionsUseCase
	rollbackDecision    *usecase.RollbackDecisionUseCase
	getDecisionHistory  *usecase.GetDecisionHistoryUseCase
	executeDecision     *usecase.ExecuteDecisionUseCase
	testDecision        *usecase.TestDecisionUseCase
	publishDecision     *usecase.PublishDecisionUseCase
	deactivateDecision  *usecase.DeactivateDecisionUseCase
	cloneDecision       *usecase.CloneDecisionUseCase
	renameDecision            *usecase.RenameDecisionUseCase
	getRuleSnapshot     *usecase.GetRuleSnapshotUseCase
	executeActiveDecisions *usecase.ExecuteActiveDecisionsUseCase
	
	logger *zap.Logger
}

// NewDecisionApplicationService creates a new DecisionApplicationService.
// This is a CONCRETE constructor - no interface returned.
func NewDecisionApplicationService(
	unitOfWork port.UnitOfWork,
	validator domainDecision.DecisionValidator,
	eventPublisher port.EventPublisher,
	cacheManager port.CacheManager,
	zenExecutor port.ZenEngineExecutor,
	config setting.Config,
	logger *zap.Logger,
) *DecisionApplicationService {
	return &DecisionApplicationService{
		// Initialize use cases with their dependencies
		createDecision:     usecase.NewCreateDecisionUseCase(unitOfWork, validator, cacheManager, eventPublisher, logger),
		updateDecision:     usecase.NewUpdateDecisionUseCase(unitOfWork, validator, cacheManager, eventPublisher, logger),
		validateDecision:   usecase.NewValidateDecisionUseCase(validator),
		deleteDecision:     usecase.NewDeleteDecisionUseCase(unitOfWork, cacheManager, eventPublisher, logger),
		getDecision:        usecase.NewGetDecisionUseCase(unitOfWork),
		listDecisions:      usecase.NewListDecisionsUseCase(unitOfWork),
		rollbackDecision:   usecase.NewRollbackDecisionUseCase(unitOfWork, cacheManager, eventPublisher, logger),
		getDecisionHistory: usecase.NewGetDecisionHistoryUseCase(unitOfWork),
		executeDecision:    usecase.NewExecuteDecisionUseCase(unitOfWork, zenExecutor, logger),
		testDecision:       usecase.NewTestDecisionUseCase(zenExecutor, logger),
		publishDecision:    usecase.NewPublishDecisionUseCase(unitOfWork, validator, cacheManager, eventPublisher, logger),
		deactivateDecision: usecase.NewDeactivateDecisionUseCase(unitOfWork, cacheManager, eventPublisher, logger),
		cloneDecision:      usecase.NewCloneDecisionUseCase(unitOfWork, validator, cacheManager, eventPublisher, logger),
		renameDecision:           usecase.NewRenameDecisionUseCase(unitOfWork, cacheManager, eventPublisher, logger),
		getRuleSnapshot:    usecase.NewGetRuleSnapshotUseCase(unitOfWork, logger),
		executeActiveDecisions: usecase.NewExecuteActiveDecisionsUseCase(unitOfWork, zenExecutor, logger),
		logger:             logger,
	}
}

// ============================================================================
// Command Methods (Write Operations)
// ============================================================================

// CreateDecision creates a new decision definition
func (s *DecisionApplicationService) CreateDecision(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
	return s.createDecision.Execute(ctx, cmd)
}

// UpdateDecision updates an existing decision definition
func (s *DecisionApplicationService) UpdateDecision(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
	return s.updateDecision.Execute(ctx, cmd)
}

// ValidateDecision validates a decision payload without persisting
func (s *DecisionApplicationService) ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
	return s.validateDecision.Execute(ctx, cmd)
}

// RollbackDecision rolls back a decision to a previous version
func (s *DecisionApplicationService) RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error) {
	return s.rollbackDecision.Execute(ctx, cmd)
}

// DeleteDecision deletes a decision by ID
func (s *DecisionApplicationService) DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
	return s.deleteDecision.Execute(ctx, cmd)
}

// ============================================================================
// Query Methods (Read Operations)
// ============================================================================

// GetDecision retrieves a decision by ID
func (s *DecisionApplicationService) GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
	return s.getDecision.Execute(ctx, query)
}

// GetDecisionHistory retrieves the audit history for a decision
func (s *DecisionApplicationService) GetDecisionHistory(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error) {
	return s.getDecisionHistory.Execute(ctx, query)
}

// ListDecisions retrieves all decisions with optional filters
func (s *DecisionApplicationService) ListDecisions(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error) {
	return s.listDecisions.Execute(ctx, query)
}

// ExecuteDecision executes a decision using Zen Engine with provided input
func (s *DecisionApplicationService) ExecuteDecision(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
	return s.executeDecision.Execute(ctx, cmd)
}

// ExecuteActiveDecisions executes all active decisions with provided input
func (s *DecisionApplicationService) ExecuteActiveDecisions(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error) {
	return s.executeActiveDecisions.Execute(ctx, cmd)
}

// TestDecision tests a draft decision payload without persisting
// Used for sandbox/preview execution before publishing
func (s *DecisionApplicationService) TestDecision(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error) {
	return s.testDecision.Execute(ctx, cmd)
}

// PublishDecision atomically saves and publishes a decision
// Combines save (payload update) + publish (status change to active) in one transaction
func (s *DecisionApplicationService) PublishDecision(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error) {
	return s.publishDecision.Execute(ctx, cmd)
}

// DeactivateDecision deactivates (soft-disables) a decision
// Sets status to inactive without deleting the decision
func (s *DecisionApplicationService) DeactivateDecision(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error) {
	return s.deactivateDecision.Execute(ctx, cmd)
}

// CloneDecision creates a copy of an existing decision with a new identity
// Useful for creating variations without starting from scratch
func (s *DecisionApplicationService) CloneDecision(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error) {
	return s.cloneDecision.Execute(ctx, cmd)
}

// RenameDecision edits the name of an existing decision
func (s *DecisionApplicationService) RenameDecision(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error) {
	return s.renameDecision.Execute(ctx, cmd)
}

// GetRuleSnapshot retrieves the compiled rule snapshot for enrollment validation
// Used by Registration Service to get pre-compiled rules for fast evaluation
func (s *DecisionApplicationService) GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error) {
	return s.getRuleSnapshot.Execute(ctx)
}
