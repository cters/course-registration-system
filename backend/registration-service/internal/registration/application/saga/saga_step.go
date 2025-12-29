package saga

import "context"

// SagaStepResult encapsulates the result of a saga step execution.
// It contains:
//   - DidExecute: true if the step actually executed (false if pre-check failed)
//   - Error: any error encountered during execution
//   - State: arbitrary data to pass to compensation (e.g., registration ID, affected counts)
type SagaStepResult struct {
	DidExecute bool
	Error      error
	State      map[string]interface{} // Arbitrary data for compensation
}

// SagaStep defines the interface for a single step in a saga.
// Each step has two phases:
//   1. Execute(ctx): Perform the action. MUST be idempotent.
//   2. Compensate(ctx, state): Rollback the action using the result's State.
//      MUST be idempotent. MUST succeed even if ctx is cancelled.
type SagaStep interface {
	// Name returns a human-readable name for this step (for logging).
	Name() string

	// Execute performs the action. Returns:
	//   - (result, nil) on success
	//   - (result, error) on failure
	//   - result.DidExecute = true/false depending on whether rollback is needed
	// MUST be idempotent: calling it multiple times with same input yields same result.
	Execute(ctx context.Context) (*SagaStepResult, error)

	// Compensate reverts the action performed in Execute.
	// Called only if Execute.DidExecute == true.
	// MUST be idempotent: calling it multiple times is safe.
	// MUST NOT fail even if ctx is cancelled—use background context if needed.
	Compensate(ctx context.Context, state map[string]interface{}) error
}

// SagaDefinition holds the ordered list of saga steps.
// Steps are executed sequentially in order.
// On first failure, remaining steps are skipped and all completed steps are rolled back in LIFO order.
type SagaDefinition struct {
	steps []SagaStep
}

// NewSagaDefinition creates a new saga with the given steps.
// Steps will be executed in order and rolled back in reverse order.
func NewSagaDefinition(steps ...SagaStep) *SagaDefinition {
	return &SagaDefinition{
		steps: steps,
	}
}

// Steps returns all saga steps.
func (s *SagaDefinition) Steps() []SagaStep {
	return s.steps
}
