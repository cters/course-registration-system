package usecase

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
	"go.uber.org/zap"
)

// ============================================================================
// Test Decision Use Case - Sandbox Execution for Draft Payloads
// ============================================================================

// TestDecisionUseCase handles testing draft decision payloads without persistence
// This allows users to validate and test decision logic before publishing
type TestDecisionUseCase struct {
	zenExecutor port.ZenEngineExecutor
	logger      *zap.Logger
}

// NewTestDecisionUseCase creates a new TestDecisionUseCase
func NewTestDecisionUseCase(
	zenExecutor port.ZenEngineExecutor,
	logger *zap.Logger,
) *TestDecisionUseCase {
	return &TestDecisionUseCase{
		zenExecutor: zenExecutor,
		logger:      logger,
	}
}

// Execute tests a draft decision payload with provided input
// This does NOT persist anything - purely for testing/validation
// Parameters:
//   - ctx: Context for cancellation
//   - cmd: TestDecisionCommand containing payload and test input
//
// Returns:
//   - TestDecisionResult with execution output, trace, and timing
func (u *TestDecisionUseCase) Execute(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error) {
	startTime := time.Now()

	// Validate command
	if err := u.validateCommand(cmd); err != nil {
		u.logger.Warn("Invalid test decision command", zap.Error(err))
		return &dto.TestDecisionResult{
			Valid:           false,
			Error:           err.Error(),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// First validate the payload structure
	if err := u.zenExecutor.ValidatePayload(cmd.Payload); err != nil {
		u.logger.Warn("Invalid decision payload for testing",
			zap.Error(err),
			zap.Int("payload_size", len(cmd.Payload)),
		)
		return &dto.TestDecisionResult{
			Valid:           false,
			Error:           fmt.Sprintf("Invalid decision payload: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Build execution input
	executionInput := u.buildExecutionInput(cmd.Input)

	// Execute the decision using Zen Engine
	output, err := u.zenExecutor.ExecuteDecision(ctx, cmd.Payload, executionInput)
	if err != nil {
		u.logger.Error("Zen Engine test execution error",
			zap.Error(err),
			zap.Int("payload_size", len(cmd.Payload)),
		)
		return &dto.TestDecisionResult{
			Valid:           true, // Payload was valid, execution had an error
			Error:           fmt.Sprintf("Execution failed: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Handle execution errors from the engine
	if output.Error != "" {
		u.logger.Warn("Decision test execution returned error",
			zap.String("error", output.Error),
		)
		return &dto.TestDecisionResult{
			Valid:           true, // Payload structure was valid
			Error:           output.Error,
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Build successful result
	result := &dto.TestDecisionResult{
		Output:          output.Result,
		Valid:           true,
		ExecutionTimeMs: time.Since(startTime).Milliseconds(),
	}

	// TODO: Add trace support when Zen Engine provides trace capability
	// For now, trace is not populated but the API supports it for future enhancement
	if cmd.Trace {
		result.Trace = []dto.TraceEntry{} // Empty trace for now
	}

	u.logger.Info("Decision test executed successfully",
		zap.Int64("execution_time_ms", result.ExecutionTimeMs),
		zap.Int("output_fields", len(output.Result)),
	)

	return result, nil
}

// validateCommand validates the TestDecisionCommand
func (u *TestDecisionUseCase) validateCommand(cmd dto.TestDecisionCommand) error {
	if len(cmd.Payload) == 0 {
		return fmt.Errorf("payload cannot be empty")
	}

	// Payload size limit (10MB max to prevent abuse)
	const maxPayloadSize = 10 * 1024 * 1024
	if len(cmd.Payload) > maxPayloadSize {
		return fmt.Errorf("payload size exceeds maximum allowed (%d bytes)", maxPayloadSize)
	}

	if cmd.Input == nil {
		return fmt.Errorf("input data cannot be nil")
	}

	return nil
}

// buildExecutionInput converts input map to execution input
func (u *TestDecisionUseCase) buildExecutionInput(flatInput map[string]interface{}) engine.ExecutionInput {
	executionInput := make(engine.ExecutionInput)

	if len(flatInput) == 0 {
		return executionInput
	}

	// Copy all input fields directly
	for k, v := range flatInput {
		executionInput[k] = v
	}

	return executionInput
}
