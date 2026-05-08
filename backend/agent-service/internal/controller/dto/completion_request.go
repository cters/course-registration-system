package dto

import "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/dto"

// CompletionRequest is the JSON body for POST /chat/completion and POST /chat/completion/stream.
type CompletionRequest struct {
	DecisionID     string `json:"decision_id"     binding:"required"`
	ConversationID string `json:"conversation_id"`
	UserMessage    string `json:"user_message"    binding:"required,min=1"`
}

func (r CompletionRequest) ToCommand() dto.ModifyGraphCommand {
	return dto.ModifyGraphCommand{
		DecisionID:     r.DecisionID,
		ConversationID: r.ConversationID,
		Message:        r.UserMessage,
	}
}
