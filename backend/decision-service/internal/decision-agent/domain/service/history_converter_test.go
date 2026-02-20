package service_test

import (
	"testing"

	"github.com/google/generative-ai-go/genai"
	"github.com/stretchr/testify/assert"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
)

func TestHistoryConverter_ToGeminiHistory(t *testing.T) {
	converter := service.NewHistoryConverter()

	t.Run("empty messages returns empty history", func(t *testing.T) {
		result := converter.ToGeminiHistory([]entities.Message{})
		assert.Empty(t, result)
	})

	t.Run("nil messages returns empty history", func(t *testing.T) {
		result := converter.ToGeminiHistory(nil)
		assert.Empty(t, result)
	})

	t.Run("single user message", func(t *testing.T) {
		messages := []entities.Message{
			{Role: "user", Content: "Thêm node quyết định"},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 1)
		assert.Equal(t, "user", result[0].Role)
		assert.Len(t, result[0].Parts, 1)
	})

	t.Run("single model message", func(t *testing.T) {
		messages := []entities.Message{
			{Role: "model", Content: "Đã thêm node thành công"},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 1)
		assert.Equal(t, "model", result[0].Role)
	})

	t.Run("assistant role maps to model", func(t *testing.T) {
		messages := []entities.Message{
			{Role: "assistant", Content: "Đã xử lý xong"},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 1)
		assert.Equal(t, "model", result[0].Role)
	})

	t.Run("multi-turn conversation preserves order", func(t *testing.T) {
		messages := []entities.Message{
			{Role: "user", Content: "Thêm node input"},
			{Role: "model", Content: "Đã thêm node input"},
			{Role: "user", Content: "Thêm node output"},
			{Role: "model", Content: "Đã thêm node output"},
			{Role: "user", Content: "Nối input với output"},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 5)
		assert.Equal(t, "user", result[0].Role)
		assert.Equal(t, "model", result[1].Role)
		assert.Equal(t, "user", result[2].Role)
		assert.Equal(t, "model", result[3].Role)
		assert.Equal(t, "user", result[4].Role)
	})

	t.Run("unknown roles are skipped", func(t *testing.T) {
		messages := []entities.Message{
			{Role: "user", Content: "Hello"},
			{Role: "system", Content: "System message"},
			{Role: "model", Content: "Hi"},
			{Role: "unknown", Content: "???"},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 2)
		assert.Equal(t, "user", result[0].Role)
		assert.Equal(t, "model", result[1].Role)
	})

	t.Run("message content is preserved", func(t *testing.T) {
		content := "Tạo graph với 3 node: input → decision → output"
		messages := []entities.Message{
			{Role: "user", Content: content},
		}

		result := converter.ToGeminiHistory(messages)

		assert.Len(t, result, 1)
		// genai.Text is a string type alias
		assert.Equal(t, genai.Text(content), result[0].Parts[0])
	})
}
