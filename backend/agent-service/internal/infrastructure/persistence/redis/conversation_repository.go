package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
)

type ConversationRepository struct {
	client      *redis.Client
	ttl         time.Duration
	maxMessages int
}

func NewConversationRepository(client *redis.Client, ttl time.Duration, maxMessages int) *ConversationRepository {
	return &ConversationRepository{client: client, ttl: ttl, maxMessages: maxMessages}
}

// convKey returns the Redis hash key for a conversation's metadata.
func convKey(id string) string { return fmt.Sprintf("agent:conv:%s", id) }

// msgKey returns the Redis list key for a conversation's messages.
func msgKey(id string) string { return fmt.Sprintf("agent:conv:%s:messages", id) }

// CreateConversation writes conversation metadata to Redis using HSetNX so repeated
// calls with the same ID are no-ops (first write wins, title is never overwritten).
func (r *ConversationRepository) CreateConversation(ctx context.Context, conv entities.Conversation) error {
	key := convKey(conv.ID)
	pipe := r.client.Pipeline()
	pipe.HSetNX(ctx, key, "title", conv.Title)
	pipe.HSetNX(ctx, key, "created_at", conv.CreatedAt.UTC().Format(time.RFC3339))
	pipe.HSetNX(ctx, key, "updated_at", conv.UpdatedAt.UTC().Format(time.RFC3339))
	pipe.Expire(ctx, key, r.ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *ConversationRepository) GetConversationByID(ctx context.Context, conversationID string) (*entities.Conversation, error) {
	key := convKey(conversationID)
	data, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("redis HGetAll %s: %w", key, err)
	}
	if len(data) == 0 {
		return nil, nil
	}

	createdAt, _ := time.Parse(time.RFC3339, data["created_at"])
	updatedAt, _ := time.Parse(time.RFC3339, data["updated_at"])

	return &entities.Conversation{
		ID:        conversationID,
		Title:     data["title"],
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (r *ConversationRepository) SaveMessage(ctx context.Context, msg entities.Message) error {
	raw, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	key := msgKey(msg.ConversationID)
	pipe := r.client.Pipeline()
	pipe.RPush(ctx, key, string(raw))
	pipe.LTrim(ctx, key, int64(-r.maxMessages), -1) // keep last N messages
	pipe.Expire(ctx, key, r.ttl)
	pipe.Expire(ctx, convKey(msg.ConversationID), r.ttl) // refresh conv TTL
	_, err = pipe.Exec(ctx)
	return err
}

func (r *ConversationRepository) GetMessagesByConversationID(
	ctx context.Context,
	conversationID string,
	limit int,
) ([]entities.Message, error) {
	key := msgKey(conversationID)
	// Fetch the last `limit` messages from the list (chronological order preserved by RPUSH)
	raw, err := r.client.LRange(ctx, key, int64(-limit), -1).Result()
	if err != nil {
		return nil, fmt.Errorf("redis LRange %s: %w", key, err)
	}

	messages := make([]entities.Message, 0, len(raw))
	for _, item := range raw {
		var msg entities.Message
		if err := json.Unmarshal([]byte(item), &msg); err != nil {
			continue // skip corrupted entries
		}
		messages = append(messages, msg)
	}
	return messages, nil
}
