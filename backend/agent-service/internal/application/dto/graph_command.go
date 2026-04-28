package dto

import agentAggregates "gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"

// ModifyGraphCommand is the input command for the modify-graph use case.
type ModifyGraphCommand struct {
	DecisionID     string
	ConversationID string
	Message        string
}

// ActionSummary summarises a single tool call result.
type ActionSummary struct {
	Action     string                 `json:"action"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	Status     string                 `json:"status"`
	Error      string                 `json:"error,omitempty"`
	Reasoning  string                 `json:"reasoning,omitempty"`
}

// ModifyGraphResult is the output of the modify-graph use case.
type ModifyGraphResult struct {
	DecisionID         string                          `json:"decision_id"`
	NewGraph           *agentAggregates.DecisionGraph  `json:"new_graph,omitempty"`
	Success            bool                            `json:"success"`
	ActionsExecuted    []ActionSummary                 `json:"actions_executed,omitempty"`
	NeedsClarification bool                            `json:"needs_clarification,omitempty"`
	Question           string                          `json:"question,omitempty"`
	Options            []string                        `json:"options,omitempty"`
	Context            string                          `json:"context,omitempty"`
	ValidationError    string                          `json:"validation_error,omitempty"`
}
