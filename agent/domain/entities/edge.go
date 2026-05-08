package entities

// Edge represents a connection between two nodes in the decision graph.
// It is an Entity with identity (ID field).
type Edge struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"`
	SourceID     string  `json:"sourceId"`
	TargetID     string  `json:"targetId"`
	SourceHandle *string `json:"sourceHandle,omitempty"` // Used for switch nodes to identify which statement the edge represents
}
