package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
)

// ConversationRepository provides persistence for conversations and messages.
// The underlying storage is Redis with a configurable TTL (for demo purposes).
type ConversationRepository interface {
	// GetMessagesByConversationID returns the last N messages for a conversation,
	// ordered chronologically (oldest first) for prompt injection.
	GetMessagesByConversationID(ctx context.Context, conversationID string, limit int) ([]entities.Message, error)

	// SaveMessage persists a single message and refreshes the conversation TTL.
	SaveMessage(ctx context.Context, msg entities.Message) error

	// CreateConversation creates a new conversation entry in Redis.
	CreateConversation(ctx context.Context, conv entities.Conversation) error

	// GetConversationByID retrieves a conversation by ID. Returns nil if not found.
	GetConversationByID(ctx context.Context, conversationID string) (*entities.Conversation, error)
}
