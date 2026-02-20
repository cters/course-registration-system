package dto

import agentdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/dto"

type CompletionRequest struct {
	DecisionID     string `json:"decision_id" binding:"required"`
	ConversationID string `json:"conversation_id" binding:"required"`
	UserMessage    string `json:"user_message" binding:"required"`
}

// ToCommand maps the HTTP request to the application-layer command.
func (r *CompletionRequest) ToCommand() agentdto.ModifyGraphCommand {
	return agentdto.ModifyGraphCommand{
		DecisionID:     r.DecisionID,
		ConversationID: r.ConversationID,
		Message:        r.UserMessage,
	}
}

type Message struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionResponse struct {
	Reply string `json:"reply"`
}