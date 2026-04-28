package service_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/domain/service"
)

func TestHistoryConverter_ToHistory(t *testing.T) {
	conv := service.NewHistoryConverter()
	now := time.Now().UTC()

	msgs := []entities.Message{
		{ID: "1", ConversationID: "c", Role: "user", Content: "hi", CreatedAt: now},
		{ID: "2", ConversationID: "c", Role: "model", Content: "hello", CreatedAt: now},
		{ID: "3", ConversationID: "c", Role: "assistant", Content: "sure", CreatedAt: now},
	}

	history := conv.ToHistory(msgs)
	require.Len(t, history, 3)
	assert.Equal(t, "user", history[0].Role)
	assert.Equal(t, "hi", history[0].Content)
	assert.Equal(t, "model", history[1].Role)
	assert.Equal(t, "model", history[2].Role) // "assistant" maps to "model"
}

func TestHistoryConverter_SkipsUnknownRoles(t *testing.T) {
	conv := service.NewHistoryConverter()
	now := time.Now().UTC()

	msgs := []entities.Message{
		{ID: "1", ConversationID: "c", Role: "system", Content: "sys", CreatedAt: now},
		{ID: "2", ConversationID: "c", Role: "user", Content: "ok", CreatedAt: now},
	}

	history := conv.ToHistory(msgs)
	require.Len(t, history, 1)
	assert.Equal(t, "user", history[0].Role)
}

func TestHistoryConverter_EmptySlice(t *testing.T) {
	conv := service.NewHistoryConverter()
	history := conv.ToHistory(nil)
	assert.Empty(t, history)
}
