package dto

import "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"

type ModifyGraphCommand struct {
	DecisionID     string `json:"decision_id" binding:"required"`
	ConversationID string `json:"conversation_id,omitempty"`
	Message        string `json:"message" binding:"required"`
}

type ModifyGraphResult struct {
	DecisionID string                    `json:"decision_id"`
	NewGraph   *aggregates.DecisionGraph `json:"new_graph,omitempty"`
	Success    bool                      `json:"success"`
	
	// Clarification flow (when AI needs more info)
	NeedsClarification bool     `json:"needs_clarification,omitempty"`
	Question           string   `json:"question,omitempty"`
	Options            []string `json:"options,omitempty"`
	Context            string   `json:"context,omitempty"`
	
	// Validation flow (when graph is invalid)
	ValidationError    string   `json:"validation_error,omitempty"`
	ValidationWarnings []string `json:"validation_warnings,omitempty"`
	
	// Action tracking (for debugging)
	ActionsExecuted []ActionSummary `json:"actions_executed,omitempty"`
	ExecutionTime   int64           `json:"execution_time_ms,omitempty"` // milliseconds
}

// ActionSummary provides transparency on what AI did
type ActionSummary struct {
	Action     string                 `json:"action"`
	Parameters map[string]interface{} `json:"parameters"`
	Status     string                 `json:"status"` // success, failed, skipped
	Error      string                 `json:"error,omitempty"`
	Reasoning  string                 `json:"reasoning,omitempty"`
}

// ClarificationResponse is sent by user when AI asks for clarification
type ClarificationResponse struct {
	ConversationID string `json:"conversation_id" binding:"required"`
	SelectedOption string `json:"selected_option" binding:"required"`
	AdditionalInfo string `json:"additional_info,omitempty"`
}