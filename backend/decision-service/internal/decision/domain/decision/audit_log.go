package decision

import (
	"time"
)

// ==============================
// Domain Models (Audit Entity)
// ==============================
//
// Audit logs are immutable domain entities that record all decision changes.
// Part of the domain model to ensure audit trail integrity and traceability.
// Following DDD: audit logs are entities within the decision aggregate boundary.

// DecisionAuditLog represents an immutable audit record
// Created whenever a decision is modified
// Immutable: cannot be updated once created
type DecisionAuditLog struct {
	ID            string                 // UUID
	DecisionName  string                 // Decision name for audit trail
	Action        string                 // "CREATE", "UPDATE", "DELETE", "ROLLBACK"
	Actor         string                 // User who made the change
	BeforeHash    string                 // Previous hash (for updates)
	AfterHash     string                 // New hash after change
	Reason        string                 // Human-readable reason for change
	Metadata      map[string]interface{} // Additional metadata
	CreatedAt     time.Time              // Timestamp when change occurred
}
