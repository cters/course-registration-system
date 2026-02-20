package entities

import "time"

type Message struct {
	ID 	  string
	ConversationID string
	Role      string
	AgentID  string
	Content   string
	Metadata  map[string]interface{}
	CreatedAt time.Time
}