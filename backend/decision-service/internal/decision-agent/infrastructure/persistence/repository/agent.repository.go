package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	agentsqlc "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/persistence/sqlc"
)

type agentRepository struct {
	queries *agentsqlc.Queries
}

func NewAgentRepository(db *sql.DB) *agentRepository {
	return &agentRepository{
		queries: agentsqlc.New(db),
	}
}

func (r *agentRepository) GetMessagesByConversationID(ctx context.Context, conversationID string, limit int) ([]entities.Message, error) {
	convUUID, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, fmt.Errorf("invalid conversation id: %w", err)
	}

	rows, err := r.queries.GetMessagesByConversationID(ctx, agentsqlc.GetMessagesByConversationIDParams{
		ConversationID: uuid.NullUUID{UUID: convUUID, Valid: true},
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	// Reverse to chronological order (query returns DESC, we need ASC for prompt)
	messages := make([]entities.Message, len(rows))
	for i, row := range rows {
		messages[len(rows)-1-i] = entities.Message{
			ID:             row.MessageID.String(),
			ConversationID: row.ConversationID.UUID.String(),
			Role:           row.MessageRole,
			Content:        row.MessageContent,
			CreatedAt:      row.CreatedAt,
		}
	}

	return messages, nil
}

func (r *agentRepository) SaveMessage(ctx context.Context, msg entities.Message) error {
	msgUUID, err := uuid.Parse(msg.ID)
	if err != nil {
		return fmt.Errorf("invalid message id: %w", err)
	}

	convUUID, err := uuid.Parse(msg.ConversationID)
	if err != nil {
		return fmt.Errorf("invalid conversation id: %w", err)
	}

	_, err = r.queries.CreateMessage(ctx, agentsqlc.CreateMessageParams{
		MessageID:      msgUUID,
		ConversationID: uuid.NullUUID{UUID: convUUID, Valid: true},
		MessageRole:    msg.Role,
		MessageContent: msg.Content,
	})
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	return nil
}

func (r *agentRepository) CreateConversation(ctx context.Context, conv entities.Conversation) error {
	convUUID, err := uuid.Parse(conv.ID)
	if err != nil {
		return fmt.Errorf("invalid conversation id: %w", err)
	}

	_, err = r.queries.CreateConversation(ctx, agentsqlc.CreateConversationParams{
		ConversationID:   convUUID,
		ConversationName: sql.NullString{String: conv.Title, Valid: conv.Title != ""},
	})
	if err != nil {
		return fmt.Errorf("failed to create conversation: %w", err)
	}

	return nil
}

func (r *agentRepository) GetConversationByID(ctx context.Context, conversationID string) (*entities.Conversation, error) {
	convUUID, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, fmt.Errorf("invalid conversation id: %w", err)
	}

	row, err := r.queries.GetByID(ctx, convUUID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	return &entities.Conversation{
		ID:        row.ConversationID.String(),
		Title:     row.ConversationName.String,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}