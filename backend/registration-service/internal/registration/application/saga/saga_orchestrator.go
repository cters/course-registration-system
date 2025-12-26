package saga

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// SagaExecutionResult tracks the overall execution of a saga.
type SagaExecutionResult struct {
	// Success indicates if all saga steps executed without error.
	Success bool

	// FailedStep is the step that failed, or nil if Success is true.
	FailedStep SagaStep

	// Error is the error from the failed step, or nil if Success is true.
	Error error

	// CompletedSteps are the steps that executed successfully (in order).
	// Used to determine which steps to roll back.
	CompletedSteps []SagaStep

	// CompletedStates maps step Name() to the SagaStepResult.State.
	// Used when compensating—passed to Compensate().
	CompletedStates map[string]map[string]interface{}

	// RolledBackSteps are the steps that were compensated (in LIFO order).
	RolledBackSteps []SagaStep

	// RollbackErrors maps step Name() to any error encountered during compensation.
	// Non-nil if any compensation failed (saga is in inconsistent state).
	RollbackErrors map[string]error
}

// SagaOrchestrator orchestrates the execution of a saga definition.
// It handles:
//   - Sequential execution of steps
//   - Rollback in reverse order (LIFO) on failure
//   - Idempotent compensation even under context cancellation
type SagaOrchestrator struct {
	logger *zap.Logger
}

// NewSagaOrchestrator creates a new saga orchestrator with a logger.
func NewSagaOrchestrator(logger *zap.Logger) *SagaOrchestrator {
	return &SagaOrchestrator{
		logger: logger,
	}
}

// Execute runs all steps in the saga definition sequentially.
// On first failure:
//   1. Remaining steps are skipped
//   2. Completed steps are rolled back in LIFO (reverse) order
//   3. Compensation is performed with background context to ensure it completes even if request is cancelled
//
// Returns a SagaExecutionResult with details about success/failure and rollback.
func (o *SagaOrchestrator) Execute(ctx context.Context, saga *SagaDefinition) *SagaExecutionResult {
	result := &SagaExecutionResult{
		Success:         true,
		CompletedSteps:  make([]SagaStep, 0),
		CompletedStates: make(map[string]map[string]interface{}),
		RolledBackSteps: make([]SagaStep, 0),
		RollbackErrors:  make(map[string]error),
	}

	// ═══════════════════════════════════════════════════════════════════════════
	// PHASE 1: EXECUTE STEPS SEQUENTIALLY
	// ═══════════════════════════════════════════════════════════════════════════
	for _, step := range saga.Steps() {
		o.logger.Info("Executing saga step", zap.String("step", step.Name()))

		stepResult, err := step.Execute(ctx)
		if err != nil {
			// Step failed
			o.logger.Error(
				"Saga step failed",
				zap.String("step", step.Name()),
				zap.Error(err),
			)
			result.Success = false
			result.FailedStep = step
			result.Error = err

			// Skip remaining steps and proceed to compensation
			break
		}

		// Step succeeded (no error, but may not have executed if pre-check failed)
		if stepResult.DidExecute {
			o.logger.Info(
				"Saga step executed",
				zap.String("step", step.Name()),
			)
			result.CompletedSteps = append(result.CompletedSteps, step)
			result.CompletedStates[step.Name()] = stepResult.State
		} else {
			// Step pre-check failed (e.g., already registered)
			// This is not an execution failure, just means no action taken
			// Don't add to CompletedSteps (no compensation needed)
			o.logger.Info(
				"Saga step pre-check failed, skipping",
				zap.String("step", step.Name()),
			)
		}
	}

	// ═══════════════════════════════════════════════════════════════════════════
	// PHASE 2: ROLLBACK ON FAILURE (LIFO ORDER)
	// ═══════════════════════════════════════════════════════════════════════════
	if !result.Success {
		o.logger.Warn(
			"Saga execution failed, initiating rollback",
			zap.String("failed_step", result.FailedStep.Name()),
			zap.Int("completed_steps", len(result.CompletedSteps)),
		)

		// Rollback in reverse order (LIFO)
		for i := len(result.CompletedSteps) - 1; i >= 0; i-- {
			step := result.CompletedSteps[i]
			stepName := step.Name()
			state := result.CompletedStates[stepName]

			o.logger.Info(
				"Compensating saga step",
				zap.String("step", stepName),
			)

			// Use background context for compensation to ensure it completes
			// even if the original request context was cancelled
			compensateCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			compensateErr := step.Compensate(compensateCtx, state)
			cancel()

			if compensateErr != nil {
				o.logger.Error(
					"Compensation failed",
					zap.String("step", stepName),
					zap.Error(compensateErr),
				)
				result.RollbackErrors[stepName] = compensateErr
			} else {
				o.logger.Info(
					"Compensation succeeded",
					zap.String("step", stepName),
				)
			}

			result.RolledBackSteps = append(result.RolledBackSteps, step)
		}

		// If any compensation failed, the saga is in an inconsistent state
		if len(result.RollbackErrors) > 0 {
			o.logger.Error(
				"Saga rollback incomplete - system may be in inconsistent state",
				zap.Int("compensation_errors", len(result.RollbackErrors)),
			)
		}
	}

	return result
}
