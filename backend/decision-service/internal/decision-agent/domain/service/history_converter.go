package service

import (
	aiTypes "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/ai"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// HistoryConverter converts domain messages to the provider-agnostic ChatMessage format.
// SDK-specific conversion (e.g. genai.Content) lives in infrastructure/service.
type HistoryConverter struct{}

func NewHistoryConverter() *HistoryConverter {
	return &HistoryConverter{}
}

// ToHistory converts domain messages to []ai.ChatMessage (oldest-first order expected).
// Role mapping: "user" → "user", "model"/"assistant" → "model"; unknown roles are skipped.
func (hc *HistoryConverter) ToHistory(messages []entities.Message) []aiTypes.ChatMessage {
	history := make([]aiTypes.ChatMessage, 0, len(messages))
	for _, msg := range messages {
		role := mapRole(msg.Role)
		if role == "" {
			continue
		}
		history = append(history, aiTypes.ChatMessage{Role: role, Content: msg.Content})
	}
	return history
}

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
