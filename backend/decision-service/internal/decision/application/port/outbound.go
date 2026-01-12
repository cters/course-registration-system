package port

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
)

// ============================================================================
// Outbound Ports - Dependencies the Application Layer needs
// ============================================================================
// These are interfaces that infrastructure layer must implement

// UnitOfWork abstracts transaction management
type UnitOfWork interface {
	// Begin starts a new transaction
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction represents a database transaction
type Transaction interface {
	// Commit commits the transaction
	Commit() error
	// Rollback rolls back the transaction
	Rollback() error
	// DecisionRepository returns the decision repository within this transaction
	DecisionRepository() decision.DecisionRepository
	// AuditRepository returns the audit repository within this transaction
	AuditRepository() decision.DecisionAuditRepository
}

// CacheManager abstracts caching of decision payloads
type CacheManager interface {
	// SetPayload stores the decision payload in cache
	SetPayload(decision *decision.DecisionDefinition) error
	// SetCurrentReference updates the current version reference
	SetCurrentReference(decision *decision.DecisionDefinition) error
	// GetPayload retrieves a decision payload from cache
	GetPayload(decisionName string, hash string) ([]byte, error)
	// GetCurrentReference retrieves the current version reference (hash)
	GetCurrentReference(decisionName string) (string, error)
	// InvalidateCache clears cache entries for a decision
	InvalidateCache(decisionName string) error
}

// EventPublisher abstracts publishing of domain events
type EventPublisher interface {
	// Publish publishes a single domain event
	Publish(event decision.DomainEvent) error
	// PublishBatch publishes multiple domain events
	PublishBatch(events []decision.DomainEvent) error
	// Subscribe adds a listener for specific event types
	Subscribe(topic string, handler func(decision.DomainEvent) error) error
}

// ZenEngineExecutor abstracts the Zen Engine (Gorules) execution
type ZenEngineExecutor interface {
	// ExecuteDecision executes a decision using Zen Engine
	ExecuteDecision(ctx context.Context, payload []byte, input engine.ExecutionInput) (*engine.ExecutionOutput, error)
	// ValidatePayload validates a decision payload without executing
	ValidatePayload(payload []byte) error
	// GetDecisionMetadata extracts metadata from the decision payload
	GetDecisionMetadata(payload []byte) (map[string]interface{}, error)
}
