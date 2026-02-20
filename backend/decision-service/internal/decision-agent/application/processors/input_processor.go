package processors

import (
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// InputProcessor handles input nodes (pass-through behavior)
type InputProcessor struct{}

func NewInputProcessor() *InputProcessor {
	return &InputProcessor{}
}

func (p *InputProcessor) Process(ctx map[string]interface{}, node *entities.Node) (string, error) {
	// Input nodes simply pass through without any processing
	return "", nil
}
