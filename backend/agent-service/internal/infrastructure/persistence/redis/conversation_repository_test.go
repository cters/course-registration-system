package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisClient "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
	repoRedis "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/persistence/redis"
)

func newTestRepo(t *testing.T) (*repoRedis.ConversationRepository, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	client := redisClient.NewClient(&redisClient.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })

	return repoRedis.NewConversationRepository(client, time.Hour, 200), mr
}

func TestCreateAndGetConversation(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	now := time.Now().UTC().Truncate(time.Second)
	conv := entities.Conversation{
		ID:        "conv-1",
		Title:     "Test conversation",
		CreatedAt: now,
		UpdatedAt: now,
	}

	require.NoError(t, repo.CreateConversation(ctx, conv))

	got, err := repo.GetConversationByID(ctx, "conv-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "conv-1", got.ID)
	assert.Equal(t, "Test conversation", got.Title)
	assert.Equal(t, now, got.CreatedAt)
}

func TestGetConversationByID_NotFound(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	got, err := repo.GetConversationByID(ctx, "does-not-exist")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestSaveAndGetMessages(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()
	convID := "conv-2"

	msgs := []entities.Message{
		{ID: "m1", ConversationID: convID, Role: "user", Content: "hello", CreatedAt: time.Now().UTC()},
		{ID: "m2", ConversationID: convID, Role: "model", Content: "world", CreatedAt: time.Now().UTC()},
	}
	for _, m := range msgs {
		require.NoError(t, repo.SaveMessage(ctx, m))
	}

	got, err := repo.GetMessagesByConversationID(ctx, convID, 10)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "m1", got[0].ID)
	assert.Equal(t, "hello", got[0].Content)
	assert.Equal(t, "m2", got[1].ID)
}

func TestGetMessages_LimitSlicesFromEnd(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()
	convID := "conv-3"

	for i := 0; i < 5; i++ {
		m := entities.Message{
			ID: string(rune('a' + i)), ConversationID: convID,
			Role: "user", Content: "msg", CreatedAt: time.Now().UTC(),
		}
		require.NoError(t, repo.SaveMessage(ctx, m))
	}

	got, err := repo.GetMessagesByConversationID(ctx, convID, 3)
	require.NoError(t, err)
	require.Len(t, got, 3)
	// limit=3 returns the last 3 messages (c, d, e)
	assert.Equal(t, "c", got[0].ID)
}

func TestGetMessages_EmptyConversation(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	got, err := repo.GetMessagesByConversationID(ctx, "no-messages", 10)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestSaveMessage_TTLRefreshed(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	convID := "conv-ttl"

	// Create conversation so the conv key exists
	require.NoError(t, repo.CreateConversation(ctx, entities.Conversation{
		ID: convID, Title: "ttl test", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))

	msg := entities.Message{ID: "mx", ConversationID: convID, Role: "user", Content: "hi", CreatedAt: time.Now().UTC()}
	require.NoError(t, repo.SaveMessage(ctx, msg))

	ttl := mr.TTL("agent:conv:" + convID + ":messages")
	assert.Greater(t, ttl, time.Duration(0))
}
