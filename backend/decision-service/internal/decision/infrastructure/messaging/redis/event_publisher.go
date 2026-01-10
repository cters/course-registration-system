package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// Redis Pub/Sub channel patterns from design document:
// - decision.events:{decision_name} - Primary channel for specific decision events
// - decision.events.all - Broadcast channel for all decision events

const (
	// Channel patterns
	decisionEventChannelPattern   = "decision.events:%s" // decision.events:{decision_name}
	decisionEventBroadcastChannel = "decision.events.all"

	// Publish timeout
	publishTimeout = 5 * time.Second
)

// redisEventPublisher implements port.EventPublisher using Redis Pub/Sub
type redisEventPublisher struct {
	client *redis.Client
}

// NewEventPublisher creates a new Redis event publisher
func NewEventPublisher(client *redis.Client) port.EventPublisher {
	return &redisEventPublisher{
		client: client,
	}
}

// Publish publishes a single domain event to Redis Pub/Sub channels
// Events are published to both the decision-specific channel and the broadcast channel
func (p *redisEventPublisher) Publish(event decision.DomainEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()

	// Convert domain event to DTO for serialization using domain event's method
	dto := event.ToEventDTO()

	// Serialize event to JSON
	payload, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("failed to serialize event: %w", err)
	}

	// Get decision name from the aggregate ID (format: "{decision_id}")
	// For broadcasting purposes, we use the aggregate type and ID
	aggregateID := event.AggregateID()

	// Publish to decision-specific channel using aggregate ID
	decisionChannel := fmt.Sprintf(decisionEventChannelPattern, aggregateID)
	if err := p.publishToChannel(ctx, decisionChannel, payload); err != nil {
		return fmt.Errorf("failed to publish to decision channel %s: %w", decisionChannel, err)
	}

	// Publish to broadcast channel (all decision events)
	if err := p.publishToChannel(ctx, decisionEventBroadcastChannel, payload); err != nil {
		return fmt.Errorf("failed to publish to broadcast channel: %w", err)
	}

	return nil
}

// PublishBatch publishes multiple domain events in order
// Each event is published to both the decision-specific channel and the broadcast channel
func (p *redisEventPublisher) PublishBatch(events []decision.DomainEvent) error {
	for _, event := range events {
		if err := p.Publish(event); err != nil {
			return err
		}
	}
	return nil
}

// PublishAll is an alias for PublishBatch for backward compatibility
func (p *redisEventPublisher) PublishAll(events []decision.DomainEvent) error {
	return p.PublishBatch(events)
}

// Subscribe adds a listener for specific event types
// topic: event type name (e.g., "DecisionCreated")
// handler: callback function to process events
func (p *redisEventPublisher) Subscribe(topic string, handler func(decision.DomainEvent) error) error {
	// This is a placeholder implementation
	// In a production system, this would be implemented with proper Redis Pub/Sub patterns
	// For now, we return nil to satisfy the interface
	return nil
}

// publishToChannel publishes a payload to a specific Redis channel
func (p *redisEventPublisher) publishToChannel(ctx context.Context, channel string, payload []byte) error {
	result := p.client.Publish(ctx, channel, payload)
	if result.Err() != nil {
		return result.Err()
	}
	return nil
}

// eventToDTO converts a domain event to an EventDTO for serialization
// Uses the domain event's native ToEventDTO method
func (p *redisEventPublisher) eventToDTO(event decision.DomainEvent) decision.EventDTO {
	return event.ToEventDTO()
}

// EventSubscriber provides subscription capabilities for decision events
// This can be used by other services to listen for decision changes
type EventSubscriber struct {
	client *redis.Client
}

// NewEventSubscriber creates a new Redis event subscriber
func NewEventSubscriber(client *redis.Client) *EventSubscriber {
	return &EventSubscriber{
		client: client,
	}
}

// SubscribeToDecision subscribes to events for a specific decision
func (s *EventSubscriber) SubscribeToDecision(ctx context.Context, decisionName string) (<-chan decision.EventDTO, error) {
	channel := fmt.Sprintf(decisionEventChannelPattern, decisionName)
	return s.subscribeToChannel(ctx, channel)
}

// SubscribeToAll subscribes to all decision events
func (s *EventSubscriber) SubscribeToAll(ctx context.Context) (<-chan decision.EventDTO, error) {
	return s.subscribeToChannel(ctx, decisionEventBroadcastChannel)
}

// subscribeToChannel creates a subscription to a Redis channel and returns a channel of events
func (s *EventSubscriber) subscribeToChannel(ctx context.Context, channel string) (<-chan decision.EventDTO, error) {
	pubsub := s.client.Subscribe(ctx, channel)

	// Verify subscription was successful
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to channel %s: %w", channel, err)
	}

	eventChan := make(chan decision.EventDTO, 100)

	go func() {
		defer close(eventChan)
		defer pubsub.Close()

		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}

				var dto decision.EventDTO
				if err := json.Unmarshal([]byte(msg.Payload), &dto); err != nil {
					// Log error but continue processing
					continue
				}

				select {
				case eventChan <- dto:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return eventChan, nil
}

// SubscribeToDecisionPattern subscribes to events matching a pattern (e.g., "decision.events:*")
func (s *EventSubscriber) SubscribeToDecisionPattern(ctx context.Context, pattern string) (<-chan decision.EventDTO, error) {
	pubsub := s.client.PSubscribe(ctx, pattern)

	// Verify subscription was successful
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to pattern %s: %w", pattern, err)
	}

	eventChan := make(chan decision.EventDTO, 100)

	go func() {
		defer close(eventChan)
		defer pubsub.Close()

		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}

				var dto decision.EventDTO
				if err := json.Unmarshal([]byte(msg.Payload), &dto); err != nil {
					// Log error but continue processing
					continue
				}

				select {
				case eventChan <- dto:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return eventChan, nil
}
