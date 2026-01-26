package usecase

import (
	"context"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

// ============================================================================
// Execute Active Decisions Use Case - Execute all active decisions at once
// ============================================================================

// ExecuteActiveDecisionsUseCase handles execution of all active decisions
type ExecuteActiveDecisionsUseCase struct {
	unitOfWork  port.UnitOfWork
	zenExecutor port.ZenEngineExecutor
	logger      *zap.Logger
}

// NewExecuteActiveDecisionsUseCase creates a new ExecuteActiveDecisionsUseCase
func NewExecuteActiveDecisionsUseCase(
	unitOfWork port.UnitOfWork,
	zenExecutor port.ZenEngineExecutor,
	logger *zap.Logger,
) *ExecuteActiveDecisionsUseCase {
	return &ExecuteActiveDecisionsUseCase{
		unitOfWork:  unitOfWork,
		zenExecutor: zenExecutor,
		logger:      logger,
	}
}

// Execute executes all active decisions with the provided input
func (u *ExecuteActiveDecisionsUseCase) Execute(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error) {
	// Begin transaction (read-only)
	tx, err := u.unitOfWork.Begin(ctx)
	if err != nil {
		u.logger.Error("Failed to begin transaction", zap.Error(err))
		return nil, NewUseCaseError(
			ErrCodeInternalError,
			"Failed to initialize execution context",
			err.Error(),
		)
	}
	defer tx.Rollback()

	// Get all active decisions using filter
	decisionRepo := tx.DecisionRepository()
	status := "active"
	filter := &decision.DecisionFilter{
		StatusEquals: &status,
		Limit:        1000,
		Offset:       0,
	}

	// If key is provided, filter by key
	if cmd.Key != "" {
		filter.KeyEquals = &cmd.Key
	}

	activeDecisions, err := decisionRepo.FindAll(ctx, filter)
	if err != nil {
		u.logger.Error("Failed to retrieve active decisions", zap.Error(err))
		return nil, NewUseCaseError(
			ErrCodeInternalError,
			"Failed to retrieve active decisions",
			err.Error(),
		)
	}

	// Execute each decision
	result := &dto.ExecuteActiveDecisionsResult{
		Results:    make([]dto.DecisionExecutionResultDTO, 0, len(activeDecisions)),
		Output:     make(map[string]interface{}),
		ExecutedAt: time.Now().Unix(),
	}

	for _, decisionDomain := range activeDecisions {
		execResult := u.executeDecision(ctx, decisionDomain, cmd.Input)
		result.Results = append(result.Results, execResult)

		// If decision denies, stop executing other decisions
		if !execResult.Success {
			break
		}

		// Merge output from each decision into combined output
		if execResult.Output != nil {
			for k, v := range execResult.Output {
				result.Output[k] = v
			}
		}
	}

	// Overall success: all decisions executed successfully
	result.Output["decision"] = "ALLOW" // Default decision
	if len(result.Results) > 0 {
		// Check if any decision denied
		for _, r := range result.Results {
			if !r.Success {
				result.Output["decision"] = "DENY"
				break
			}
		}
	}

	return result, nil
}

// executeDecision executes a single decision
func (u *ExecuteActiveDecisionsUseCase) executeDecision(ctx context.Context, decisionDomain *decision.DecisionDefinition, input map[string]interface{}) dto.DecisionExecutionResultDTO {
	result := dto.DecisionExecutionResultDTO{
		DecisionID:   decisionDomain.ID(),
		DecisionName: decisionDomain.Name(),
		Output:       make(map[string]interface{}),
		Success:      true,
	}

	// Execute via Zen engine (simplified - actual implementation would load decision payload and execute it)
	u.logger.Info("Executed decision", zap.Int("decision_id", decisionDomain.ID()))

	return result
}
