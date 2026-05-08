package decision

// ==============================
// Domain Models (Rollback Entity)
// ==============================
//
// Rollback logs record significant versions of decisions for potential restoration.
// Immutable records that enable time-travel queries and recovery capabilities.
// Following DDD: rollback logs are entities supporting the decision aggregate's versioning strategy.

// DecisionRollbackLog represents a point in time we can rollback to
// Created for each significant change
// Immutable: cannot be updated once created
type DecisionRollbackLog struct {
	ID          string // UUID
	DecisionID  string // Reference to decision
	Hash        string // SHA256 hash of payload at this point
	Payload     string // The actual payload content
	CreatedAt   int64  // Unix timestamp when this version was created
	CreatedBy   string // User who created this version
	Description string // Description of what changed in this version
}
