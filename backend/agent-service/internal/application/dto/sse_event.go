package dto

import "encoding/json"

const (
	SSEEventThinking       = "thinking"
	SSEEventActionStarted  = "action_started"
	SSEEventActionComplete = "action_complete"
	SSEEventValidating     = "validating"
	SSEEventPersisting     = "persisting"
	SSEEventGraphUpdated   = "graph_updated"
	SSEEventClarification  = "clarification"
	SSEEventError          = "error"
	SSEEventDone           = "done"
)

type SSEEvent struct {
	Type    string             `json:"type"`
	Step    string             `json:"step,omitempty"`
	Message string             `json:"message,omitempty"`
	Action  string             `json:"action,omitempty"`
	Index   int                `json:"index,omitempty"`
	Total   int                `json:"total,omitempty"`
	Status  string             `json:"status,omitempty"`
	Payload *ModifyGraphResult `json:"payload,omitempty"`
}

func (e SSEEvent) JSON() string {
	b, _ := json.Marshal(e)
	return string(b)
}
