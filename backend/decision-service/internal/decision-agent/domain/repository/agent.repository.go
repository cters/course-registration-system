package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// AgentRepository provides persistence for conversations and messages.
type AgentRepository interface {
	// GetMessagesByConversationID returns the last N messages for a conversation,
	// ordered from oldest to newest (chronological order for prompt injection).
	GetMessagesByConversationID(ctx context.Context, conversationID string, limit int) ([]entities.Message, error)

	// SaveMessage persists a single message to the database.
	SaveMessage(ctx context.Context, msg entities.Message) error

	// CreateConversation creates a new conversation record.
	CreateConversation(ctx context.Context, conv entities.Conversation) error

	// GetConversationByID retrieves a conversation by its ID.
	GetConversationByID(ctx context.Context, conversationID string) (*entities.Conversation, error)
}