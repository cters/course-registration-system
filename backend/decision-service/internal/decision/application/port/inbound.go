package port

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
)

// ============================================================================
// Inbound Ports - What the outside world (HTTP/gRPC) calls
// ============================================================================
// These define the use cases exposed by the application layer

// DecisionApplicationService defines all decision management use cases
// This is the ONLY interface exposed to the presentation layer (HTTP handlers)
type DecisionApplicationService interface {
	// CreateDecision creates a new decision definition
	CreateDecision(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error)

	// UpdateDecision updates an existing decision definition
	UpdateDecision(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)

	// ValidateDecision validates a decision payload without persisting
	ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error)

	// RollbackDecision rolls back a decision to a previous version
	RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error)

	// DeleteDecision deletes a decision by ID
	DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error

	// GetDecision retrieves a decision by its ID
	GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error)

	// GetDecisionHistory retrieves the audit history for a decision
	GetDecisionHistory(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error)

	// ListDecisions retrieves all decisions with optional filters
	ListDecisions(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error)

	// ExecuteDecision executes a decision using Zen Engine with provided input
	ExecuteDecision(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error)

	// ExecuteActiveDecisions executes all active decisions with provided input
	ExecuteActiveDecisions(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error)

	// TestDecision tests a draft decision payload without persisting
	TestDecision(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error)

	// PublishDecision atomically saves and publishes a decision
	PublishDecision(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error)

	// DeactivateDecision deactivates (soft-disables) a decision
	DeactivateDecision(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error)

	// CloneDecision creates a copy of an existing decision with a new identity
	CloneDecision(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error)

	// RenameDecision edits the name of an existing decision
	RenameDecision(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error)

	// GetRuleSnapshot retrieves the compiled rule snapshot for enrollment validation
	GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error)

	// PatchGraph updates only the payload of a decision; other fields are unchanged.
	// Used by the agent-service to persist AI-modified graphs.
	PatchGraph(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)
}
