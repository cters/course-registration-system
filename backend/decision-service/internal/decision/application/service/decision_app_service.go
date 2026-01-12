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
