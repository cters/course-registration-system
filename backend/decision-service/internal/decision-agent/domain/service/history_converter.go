package service

import (
	"github.com/google/generative-ai-go/genai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// HistoryConverter converts domain messages to Gemini-compatible format.
// This keeps Gemini SDK details out of the usecase layer.
type HistoryConverter struct{}

func NewHistoryConverter() *HistoryConverter {
	return &HistoryConverter{}
}

// ToGeminiHistory converts domain messages to []*genai.Content.
// Messages must be in chronological order (oldest first).
// Role mapping: "user" → "user", "model"/"assistant" → "model"
func (hc *HistoryConverter) ToGeminiHistory(messages []entities.Message) []*genai.Content {
	history := make([]*genai.Content, 0, len(messages))

	for _, msg := range messages {
		role := mapRole(msg.Role)
		if role == "" {
			continue // skip unknown roles
		}

		history = append(history, &genai.Content{
			Role:  role,
			Parts: []genai.Part{genai.Text(msg.Content)},
		})
	}

	return history
}

// mapRole converts domain message roles to Gemini roles.
func mapRole(role string) string {
	switch role {
	case "user":
		return "user"
	case "model", "assistant":
		return "model"
	default:
		return ""
	}
}
