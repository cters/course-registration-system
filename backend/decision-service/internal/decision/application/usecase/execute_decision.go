package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
	"go.uber.org/zap"
)

// ============================================================================
// Execute Decision Use Case - Zen Engine Execution
// ============================================================================

// ExecuteDecisionUseCase handles decision execution using Zen Engine
type ExecuteDecisionUseCase struct {
	unitOfWork  port.UnitOfWork
	zenExecutor port.ZenEngineExecutor
	logger      *zap.Logger
}

// NewExecuteDecisionUseCase creates a new ExecuteDecisionUseCase
func NewExecuteDecisionUseCase(
	unitOfWork port.UnitOfWork,
	zenExecutor port.ZenEngineExecutor,
	logger *zap.Logger,
) *ExecuteDecisionUseCase {
	return &ExecuteDecisionUseCase{
		unitOfWork:  unitOfWork,
		zenExecutor: zenExecutor,
		logger:      logger,
	}
}

// Execute executes a decision by ID with the provided input
// Parameters:
//   - ctx: Context for cancellation
//   - cmd: ExecuteDecisionCommand containing decision ID and input data
//
// Returns:
//   - ExecuteDecisionResult with execution output or error
func (u *ExecuteDecisionUseCase) Execute(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
	// Validate command
	if err := u.validateCommand(cmd); err != nil {
		u.logger.Warn("Invalid execute decision command", zap.Error(err))
		return nil, NewUseCaseError(
			ErrCodeInvalidInput,
			"Invalid execution request",
			err.Error(),
		)
	}

	// Begin transaction (read-only)
	tx, err := u.unitOfWork.Begin(ctx)
	if err != nil {
		u.logger.Error("Failed to begin transaction", zap.Error(err))
		return nil, NewTransactionError("execute_decision", err)
	}
	defer tx.Rollback()

	// Fetch the decision by ID
	decisionAgg, err := tx.DecisionRepository().FindByID(ctx, cmd.DecisionID)
	if err != nil {
		u.logger.Warn("Decision not found", zap.Int("decision_id", cmd.DecisionID), zap.Error(err))
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", cmd.DecisionID))
	}

	if decisionAgg == nil {
		u.logger.Warn("Decision not found", zap.Int("decision_id", cmd.DecisionID))
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", cmd.DecisionID))
	}

	// Check if decision is active
	if decisionAgg.Status() != decision.Active {
		u.logger.Warn("Cannot execute inactive decision", zap.Int("decision_id", cmd.DecisionID))
		return nil, NewUseCaseError(
			ErrCodeInvalidInput,
			"Decision is not active",
			fmt.Sprintf("Decision status is %s", decisionAgg.Status().Value()),
		)
	}

	// Get the decision payload
	payload := decisionAgg.Payload()

	// Convert input data to ExecutionInput with nested structure
	executionInput := u.buildExecutionInput(cmd.Input)

	// Execute the decision using Zen Engine
	output, err := u.zenExecutor.ExecuteDecision(ctx, payload, executionInput)
	if err != nil {
		u.logger.Error("Zen Engine execution error",
			zap.Error(err),
			zap.Int("decision_id", cmd.DecisionID),
			zap.Any("input", executionInput),
		)
		return nil, NewUseCaseError(
			ErrCodeInvalidInput,
			"Decision execution failed",
			err.Error(),
		)
	}

	// Handle execution errors
	if output.Error != "" {
		u.logger.Warn("Decision execution returned error",
			zap.Int("decision_id", cmd.DecisionID),
			zap.String("error", output.Error),
		)
		return nil, NewUseCaseError(
			ErrCodeInvalidInput,
			"Decision execution error",
			output.Error,
		)
	}

	// Build response
	result := &dto.ExecuteDecisionResult{
		DecisionID: cmd.DecisionID,
		Output:     output.Result,
		ExecutedAt: json.Number(fmt.Sprintf("%d", getCurrentTimeMillis())),
	}

	return result, nil
}

// validateCommand validates the ExecuteDecisionCommand
func (u *ExecuteDecisionUseCase) validateCommand(cmd dto.ExecuteDecisionCommand) error {
	if cmd.DecisionID <= 0 {
		return fmt.Errorf("decision ID must be positive")
	}

	if cmd.Input == nil {
		return fmt.Errorf("input data cannot be nil")
	}

	return nil
}

// buildExecutionInput converts input map to execution input
// Passes the entire input structure as-is (the whole request body)
// Examples:
//   {"input": {"value": 1}} -> {"input": {"value": 1}}
//   {"value": 1, "name": "test"} -> {"value": 1, "name": "test"}
func (u *ExecuteDecisionUseCase) buildExecutionInput(flatInput map[string]interface{}) engine.ExecutionInput {
	executionInput := make(engine.ExecutionInput)
	
	if len(flatInput) == 0 {
		return executionInput
	}

	// Copy all input fields directly (entire request body is the input)
	for k, v := range flatInput {
		executionInput[k] = v
	}

	return executionInput
}

// getCurrentTimeMillis returns current time in milliseconds
func getCurrentTimeMillis() int64 {
	// This could use time.Now().UnixMilli() for production
	return 0
}

// getKeys extracts keys from a map for logging
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
