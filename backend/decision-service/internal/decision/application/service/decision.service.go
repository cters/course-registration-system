package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
)

// ============================================================================
// Service Interface
// ============================================================================

// DecisionService defines the interface for decision management use cases
type DecisionService interface {
	// CreateDecision creates a new decision definition
	CreateDecision(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error)

	// UpdateDecision updates an existing decision definition
	UpdateDecision(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)

	// ValidateDecision validates a decision payload without persisting
	ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error)

	// RollbackDecision rolls back a decision to a previous version
	RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error)

	// DeleteDecision deletes a decision by name
	DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error

	// GetDecision retrieves a decision by its numeric ID
	GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error)

	// GetDecisionHistory retrieves the audit history for a decision
	GetDecisionHistory(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error)

	// ListDecisions retrieves all decisions with optional filters
	ListDecisions(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error)

	// ExecuteDecision executes a decision using Zen Engine with provided input
	ExecuteDecision(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error)

	// ExecuteActiveDecisions executes all active decisions with provided input
	// Decision Service determines which decisions to execute based on status
	ExecuteActiveDecisions(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error)

	// TestDecision tests a draft decision payload without persisting
	// Used for sandbox/preview execution before publishing
	TestDecision(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error)

	// PublishDecision atomically saves and publishes a decision
	// Combines save (payload update) + publish (status change to active) in one transaction
	PublishDecision(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error)

	// DeactivateDecision deactivates (soft-disables) a decision
	// Sets status to inactive without deleting the decision
	DeactivateDecision(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error)

	// CloneDecision creates a copy of an existing decision with a new identity
	// Useful for creating variations without starting from scratch
	CloneDecision(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error)

	// RenameDecision edits the name of an existing decision
	RenameDecision(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error)

	// GetRuleSnapshot retrieves the compiled rule snapshot for enrollment validation
	// Used by Registration Service to get pre-compiled rules for fast evaluation
	GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error)
}

// ============================================================================
// Command Service Interface (Write Operations Only)
// ============================================================================

// DecisionCommandService defines write operations for decision management
// Implements Command part of CQRS pattern
type DecisionCommandService interface {
	CreateDecision(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error)
	UpdateDecision(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)
	ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error)
	RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error)
	DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error
	PublishDecision(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error)
	DeactivateDecision(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error)
	CloneDecision(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error)
	RenameDecision(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error)
}

// ============================================================================
// Query Service Interface (Read Operations Only)
// ============================================================================

// DecisionQueryService defines read operations for decision management
// Implements Query part of CQRS pattern
type DecisionQueryService interface {
	GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error)
	GetDecisionHistory(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error)
	ListDecisions(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error)
	GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error)
}

// ============================================================================
// Execution Service Interface (Business Logic Operations)
// ============================================================================

// DecisionExecutionService defines decision execution operations
type DecisionExecutionService interface {
	ExecuteDecision(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error)
	ExecuteActiveDecisions(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error)
	TestDecision(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error)
}
