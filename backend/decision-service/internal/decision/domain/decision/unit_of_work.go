package decision

// ==============================
// Unit of Work Pattern
// ==============================
//
// Coordinates multiple repositories in a single transaction.
// Ensures consistency across multiple aggregate operations.
// Following DDD: ensures transaction boundaries for aggregate root operations.

// UnitOfWork coordinates multiple repositories in a single transaction
// Ensures consistency across multiple aggregate operations
// Implements the Unit of Work pattern
type UnitOfWork interface {
	// Repositories
	Decisions() DecisionRepository
	AuditLogs() DecisionAuditRepository
	RollbackLogs() DecisionRollbackRepository

	// Transaction management
	Begin() error
	Commit() error
	Rollback() error

	// Check transaction state
	InTransaction() bool
}
