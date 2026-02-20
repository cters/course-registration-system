package processors

import (
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// OutputProcessor handles output nodes (termination behavior)
type OutputProcessor struct{}

func NewOutputProcessor() *OutputProcessor {
	return &OutputProcessor{}
}

func (p *OutputProcessor) Process(ctx map[string]interface{}, node *entities.Node) (string, error) {
	// Output nodes mark the end of execution
	return "", nil
}
