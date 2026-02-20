package decision

import (
	"context"
)

// ==============================
// Repository Ports (Interfaces)
// ==============================
//
// These interfaces define contracts for persisting decision aggregates.
// Implementation is provided by the infrastructure layer (PostgreSQL, etc).
// Following DDD: repository ports belong to the domain, implementations in infrastructure.

// DecisionRepository defines the contract for persisting decision aggregates
// This is a port that the infrastructure layer must implement
type DecisionRepository interface {
	// Save persists a new decision aggregate
	// Must raise DecisionCreatedEvent if successful
	// Invariant: decision must have valid DecisionID
	Save(ctx context.Context, decision *DecisionDefinition) error

	// Update persists changes to an existing decision
	// Invariant: decision must already exist (caller responsible for checking)
	Update(ctx context.Context, decision *DecisionDefinition) error

	// FindByID retrieves a decision by its ID
	// Returns nil, nil if decision not found
	FindByID(ctx context.Context, id int) (*DecisionDefinition, error)

	// FindByName retrieves a decision by its unique name
	// Returns nil, nil if decision not found
	FindByName(ctx context.Context, name string) (*DecisionDefinition, error)

	// FindByKey retrieves a decision by its unique key
	// Returns nil, nil if decision not found
	FindByKey(ctx context.Context, key DecisionKey) (*DecisionDefinition, error)

	// FindAll retrieves all decisions matching the given filter
	// Returns empty slice if no decisions match
	FindAll(ctx context.Context, filter *DecisionFilter) ([]*DecisionDefinition, error)

	// Delete marks a decision as deleted (soft delete)
	// Invariant: decision must exist
	// Raises DecisionDeletedEvent if successful
	Delete(ctx context.Context, id int, deletedBy string) error

	// ExistsByName checks if a decision with given name exists
	ExistsByName(ctx context.Context, name string) (bool, error)

	// ExistsByID checks if a decision with given ID exists
	ExistsByID(ctx context.Context, id int) (bool, error)

	// GetVersionHistory retrieves all audit records for a decision
	// Ordered by timestamp descending (newest first)
	GetVersionHistory(ctx context.Context, decisionID int) ([]*DecisionAuditLog, error)

	// Count returns the total number of decisions (excluding deleted ones)
	Count(ctx context.Context) (int64, error)
}

// DecisionAuditRepository defines the contract for audit logging
// Separate repository for audit concerns (separation of concerns)
// Audit logs are immutable once created
type DecisionAuditRepository interface {
	// Log records an audit entry for a decision change
	Log(ctx context.Context, audit *DecisionAuditLog) error

	// FindByDecisionID retrieves all audit logs for a decision
	// Returns in reverse chronological order
	FindByDecisionID(ctx context.Context, decisionID int) ([]*DecisionAuditLog, error)

	// FindByUser retrieves all audit logs created by a specific user
	FindByUser(ctx context.Context, userID int) ([]*DecisionAuditLog, error)

	// DeleteAuditLogsByDecisionID removes all audit logs for a deleted decision
	DeleteAuditLogsByDecisionID(ctx context.Context, decisionID int) error
}

// DecisionRollbackRepository defines the contract for managing rollback history
// Tracks available rollback points and enables reverting to previous versions
type DecisionRollbackRepository interface {
	// SaveRollbackPoint creates a new rollback point
	SaveRollbackPoint(ctx context.Context, rollback *DecisionRollbackLog) error

	// GetRollbackPoints retrieves available rollback points for a decision
	// Returns in reverse chronological order (most recent first)
	GetRollbackPoints(ctx context.Context, decisionID int) ([]*DecisionRollbackLog, error)

	// CanRollback checks if rollback is possible to given hash
	CanRollback(ctx context.Context, decisionID int, targetHash string) (bool, error)

	// GetRollbackPoint retrieves a specific rollback point by hash
	GetRollbackPoint(ctx context.Context, decisionID int, hash string) (*DecisionRollbackLog, error)

	// DeleteRollbackLogsByDecisionID removes all rollback logs for a deleted decision
	DeleteRollbackLogsByDecisionID(ctx context.Context, decisionID int) error
}
