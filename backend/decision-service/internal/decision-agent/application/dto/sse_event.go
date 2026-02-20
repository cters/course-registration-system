package dto

import "encoding/json"

// SSEEventType classifies the kind of Server-Sent Event emitted during graph modification.
type SSEEventType string

const (
	// Pipeline progress events
	SSEEventThinking       SSEEventType = "thinking"
	SSEEventActionStarted  SSEEventType = "action_started"
	SSEEventActionComplete SSEEventType = "action_completed"
	SSEEventValidating     SSEEventType = "validating"
	SSEEventPersisting     SSEEventType = "persisting"

	// Terminal events
	SSEEventGraphUpdated   SSEEventType = "graph_updated"
	SSEEventClarification  SSEEventType = "clarification"
	SSEEventError          SSEEventType = "error"
	SSEEventDone           SSEEventType = "done"
)

// SSEEvent is the payload streamed to the client via Server-Sent Events.
type SSEEvent struct {
	Type    SSEEventType `json:"type"`
	Step    string       `json:"step,omitempty"`
	Message string       `json:"message,omitempty"`

	// Action-level fields (for action_started / action_completed)
	Action string `json:"action,omitempty"`
	Index  int    `json:"index,omitempty"`
	Total  int    `json:"total,omitempty"`
	Status string `json:"status,omitempty"`

	// Payload carries the final result or graph data
	Payload interface{} `json:"payload,omitempty"`
}

// JSON serialises the event for SSE "data:" lines.
func (e SSEEvent) JSON() string {
	b, _ := json.Marshal(e)
	return string(b)
}
