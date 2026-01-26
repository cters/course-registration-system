package decision

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ==============================
// Domain Event Abstractions
// ==============================

// DomainEvent is the base interface for all domain events
// Represents a fact about something that happened in the domain
// Domain events are:
// - Immutable records of domain changes
// - Used for event sourcing capability
// - Published to event bus for cross-aggregate communication
// - Different from application events (fired after transaction)
type DomainEvent interface {
	// EventID returns the unique identifier of this event
	EventID() string

	// EventType returns the event type name
	EventType() string

	// OccurredAt returns the timestamp when the event occurred
	OccurredAt() time.Time

	// AggregateID returns the ID of the aggregate that raised this event
	AggregateID() string

	// AggregateType returns the type of aggregate
	AggregateType() string

	// ToEventDTO converts domain event to serializable DTO for publishing
	ToEventDTO() EventDTO
}

// BaseEvent provides common event functionality
// Embedded in concrete event types to reduce boilerplate
type BaseEvent struct {
	id         string
	eventType  string
	occurredAt time.Time
	aggregateID string
}

// NewBaseEvent creates a new base event
// id: unique event identifier (usually UUID)
// eventType: type name of the event
// aggregateID: ID of aggregate that raised the event
func NewBaseEvent(eventType, aggregateID string) BaseEvent {
	return BaseEvent{
		id:          uuid.New().String(),
		eventType:   eventType,
		occurredAt:  time.Now().UTC(),
		aggregateID: aggregateID,
	}
}

func (e BaseEvent) EventID() string {
	return e.id
}

func (e BaseEvent) EventType() string {
	return e.eventType
}

func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}

func (e BaseEvent) AggregateID() string {
	return e.aggregateID
}

func (e BaseEvent) AggregateType() string {
	return "Decision"
}

// ==============================
// Concrete Domain Events
// ==============================

// DecisionCreatedEvent occurs when a decision is created
// Used to:
// - Trigger projection updates
// - Notify subscribed services
// - Support event sourcing replay
type DecisionCreatedEvent struct {
	BaseEvent
	Name        string
	Description string
	Payload     string // JSON payload as string
	CreatedBy   string
	Status      string
}

// NewDecisionCreatedEvent creates a new decision created event
// Invariant: All fields must be non-empty
func NewDecisionCreatedEvent(
	id string,
	name string,
	description string,
	payload string,
	createdBy string,
	status string,
) *DecisionCreatedEvent {
	return &DecisionCreatedEvent{
		BaseEvent:   NewBaseEvent("DecisionCreated", id),
		Name:        name,
		Description: description,
		Payload:     payload,
		CreatedBy:   createdBy,
		Status:      status,
	}
}

func (e *DecisionCreatedEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:      e.EventID(),
		EventType:    e.EventType(),
		OccurredAt:   e.OccurredAt(),
		AggregateID:  e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"name":        e.Name,
			"description": e.Description,
			"payload":     e.Payload,
			"created_by":  e.CreatedBy,
			"status":      e.Status,
		},
	}
}

// DecisionUpdatedEvent occurs when a decision payload is updated
// Invariant: All fields are required
type DecisionUpdatedEvent struct {
	BaseEvent
	OldPayload string // Previous payload for versioning
	NewPayload string // New payload
	UpdatedBy  string
	Hash       string // New payload hash
}

// NewDecisionUpdatedEvent creates a new decision updated event
func NewDecisionUpdatedEvent(
	id string,
	oldPayload string,
	newPayload string,
	updatedBy string,
	hash string,
) *DecisionUpdatedEvent {
	return &DecisionUpdatedEvent{
		BaseEvent:  NewBaseEvent("DecisionUpdated", id),
		OldPayload: oldPayload,
		NewPayload: newPayload,
		UpdatedBy:  updatedBy,
		Hash:       hash,
	}
}

func (e *DecisionUpdatedEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:       e.EventID(),
		EventType:     e.EventType(),
		OccurredAt:    e.OccurredAt(),
		AggregateID:   e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"old_payload": e.OldPayload,
			"new_payload": e.NewPayload,
			"updated_by":  e.UpdatedBy,
			"hash":        e.Hash,
		},
	}
}

// DecisionDeletedEvent occurs when a decision is deleted
type DecisionDeletedEvent struct {
	BaseEvent
	DeletedBy string
	Reason    string
}

// NewDecisionDeletedEvent creates a new decision deleted event
func NewDecisionDeletedEvent(id string, deletedBy string, reason string) *DecisionDeletedEvent {
	return &DecisionDeletedEvent{
		BaseEvent: NewBaseEvent("DecisionDeleted", id),
		DeletedBy: deletedBy,
		Reason:    reason,
	}
}

func (e *DecisionDeletedEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:       e.EventID(),
		EventType:     e.EventType(),
		OccurredAt:    e.OccurredAt(),
		AggregateID:   e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"deleted_by": e.DeletedBy,
			"reason":     e.Reason,
		},
	}
}

// DecisionRolledBackEvent occurs when a decision is rolled back to a previous version
type DecisionRolledBackEvent struct {
	BaseEvent
	SourceHash      string // Hash of version being reverted
	TargetHash      string // Hash of target version to restore
	RolledBackBy    string
	Description     string
}

// NewDecisionRolledBackEvent creates a new decision rolled back event
func NewDecisionRolledBackEvent(
	id string,
	sourceHash string,
	targetHash string,
	rolledBackBy string,
	description string,
) *DecisionRolledBackEvent {
	return &DecisionRolledBackEvent{
		BaseEvent:       NewBaseEvent("DecisionRolledBack", id),
		SourceHash:      sourceHash,
		TargetHash:      targetHash,
		RolledBackBy:    rolledBackBy,
		Description:     description,
	}
}

func (e *DecisionRolledBackEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:       e.EventID(),
		EventType:     e.EventType(),
		OccurredAt:    e.OccurredAt(),
		AggregateID:   e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"source_hash":    e.SourceHash,
			"target_hash":    e.TargetHash,
			"rolled_back_by": e.RolledBackBy,
			"description":    e.Description,
		},
	}
}

// DecisionStatusChangedEvent occurs when decision status changes (active/inactive)
type DecisionStatusChangedEvent struct {
	BaseEvent
	OldStatus string
	NewStatus string
	ChangedBy string
	Reason    string
}

// NewDecisionStatusChangedEvent creates a new status changed event
func NewDecisionStatusChangedEvent(
	id string,
	oldStatus string,
	newStatus string,
	changedBy string,
	reason string,
) *DecisionStatusChangedEvent {
	return &DecisionStatusChangedEvent{
		BaseEvent: NewBaseEvent("DecisionStatusChanged", id),
		OldStatus: oldStatus,
		NewStatus: newStatus,
		ChangedBy: changedBy,
		Reason:    reason,
	}
}

func (e *DecisionStatusChangedEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:       e.EventID(),
		EventType:     e.EventType(),
		OccurredAt:    e.OccurredAt(),
		AggregateID:   e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"old_status": e.OldStatus,
			"new_status": e.NewStatus,
			"changed_by": e.ChangedBy,
			"reason":     e.Reason,
		},
	}
}

// DecisionNameEditedEvent occurs when a decision's name is edited
type DecisionNameEditedEvent struct {
	BaseEvent
	Name     string
	EditedBy string
}

// NewDecisionNameEditedEvent creates a new name edited event
func NewDecisionNameEditedEvent(
	id int,
	name string,
	editedBy string,
	occurredAt time.Time,
) *DecisionNameEditedEvent {
	event := &DecisionNameEditedEvent{
		BaseEvent: NewBaseEvent("DecisionNameEdited", ""),
		Name:      name,
		EditedBy:  editedBy,
	}
	event.BaseEvent.aggregateID = string(rune(id))
	event.BaseEvent.occurredAt = occurredAt
	return event
}

func (e *DecisionNameEditedEvent) ToEventDTO() EventDTO {
	return EventDTO{
		EventID:       e.EventID(),
		EventType:     e.EventType(),
		OccurredAt:    e.OccurredAt(),
		AggregateID:   e.AggregateID(),
		AggregateType: e.AggregateType(),
		Payload: map[string]interface{}{
			"name":      e.Name,
			"edited_by": e.EditedBy,
		},
	}
}

// ==============================
// Event DTO (Data Transfer Object)
// ==============================

// EventDTO is a serializable representation of a domain event
// Used for:
// - Publishing to message brokers (Redis Pub/Sub, RabbitMQ)
// - Storing in event sourcing database
// - Transmitting across service boundaries
type EventDTO struct {
	EventID       string                 `json:"event_id"`
	EventType     string                 `json:"event_type"`
	OccurredAt    time.Time              `json:"occurred_at"`
	AggregateID   string                 `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	Payload       map[string]interface{} `json:"payload"`
}

// MarshalJSON customizes JSON marshaling for EventDTO
func (e EventDTO) MarshalJSON() ([]byte, error) {
	type Alias EventDTO
	return json.Marshal(&struct {
		OccurredAt string `json:"occurred_at"`
		*Alias
	}{
		OccurredAt: e.OccurredAt.UTC().Format(time.RFC3339),
		Alias:      (*Alias)(&e),
	})
}

// ==============================
// Event Publisher (Port)
// ==============================

// EventPublisher defines the interface for publishing domain events
// This is a port that the infrastructure (e.g., Redis) must implement
// Segregates domain logic from infrastructure concerns
type EventPublisher interface {
	// Publish sends a domain event to all subscribers
	// Implementations must be idempotent and handle transient failures
	Publish(event DomainEvent) error

	// PublishBatch publishes multiple events atomically
	PublishBatch(events []DomainEvent) error

	// Subscribe adds a listener for specific event types
	// topic: event type name (e.g., "DecisionCreated")
	// handler: callback function to process events
	Subscribe(topic string, handler func(DomainEvent) error) error
}
