package processors

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// ProcessorRegistry manages the mapping of node types to their processors
type ProcessorRegistry struct {
	processors map[string]NodeProcessor
}

// NewProcessorRegistry creates a registry with all standard processors
func NewProcessorRegistry() *ProcessorRegistry {
	return &ProcessorRegistry{
		processors: map[string]NodeProcessor{
			"inputNode":         NewInputProcessor(),
			"outputNode":        NewOutputProcessor(),
			"switchNode":        NewSwitchProcessor(),
			"expressionNode":    NewExpressionProcessor(),
			"decisionTableNode": NewTableProcessor(),
		},
	}
}

// GetProcessor retrieves the appropriate processor for a node type
func (r *ProcessorRegistry) GetProcessor(nodeType string) (NodeProcessor, error) {
	processor, exists := r.processors[nodeType]
	if !exists {
		return nil, fmt.Errorf("unknown node type: %s", nodeType)
	}
	return processor, nil
}

// ProcessNode is the main entry point for processing any node using the strategy pattern
func (r *ProcessorRegistry) ProcessNode(ctx map[string]interface{}, node *entities.Node) (string, error) {
	processor, err := r.GetProcessor(string(node.Type))
	if err != nil {
		return "", fmt.Errorf("failed to get processor for node %s: %w", node.ID, err)
	}

	return processor.Process(ctx, node)
}

// DefaultRegistry is a package-level registry for convenience
var DefaultRegistry = NewProcessorRegistry()

// ProcessNode is a convenience function that uses the default registry
func ProcessNode(ctx map[string]interface{}, node *entities.Node) (string, error) {
	return DefaultRegistry.ProcessNode(ctx, node)
}
