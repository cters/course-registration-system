package processors

import (
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// NodeProcessor defines the strategy interface for processing different node types
type NodeProcessor interface {
	// Process executes the node's logic and returns the result ID (for routing) and any error
	// For switch nodes: returns the statement ID to follow
	// For expression nodes: mutates ctx and returns empty string
	// For input/output nodes: returns empty string
	Process(ctx map[string]interface{}, node *entities.Node) (string, error)
}
