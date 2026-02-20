package services

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/processors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

type GraphExecutionService struct {
	processorRegistry *processors.ProcessorRegistry
	executor          *GraphExecutor
}

func NewGraphExecutionService(registry *processors.ProcessorRegistry) *GraphExecutionService {
	return &GraphExecutionService{
		processorRegistry: registry,
		executor:          NewGraphExecutor(registry),
	}
}

func NewDefaultGraphExecutionService() *GraphExecutionService {
	registry := processors.DefaultRegistry
	return &GraphExecutionService{
		processorRegistry: registry,
		executor:          NewGraphExecutor(registry),
	}
}

func (s *GraphExecutionService) Execute(
	graph *aggregates.DecisionGraph,
	inputData map[string]interface{},
) (map[string]interface{}, error) {
	if graph == nil {
		return nil, fmt.Errorf("graph cannot be nil")
	}

	if len(graph.Nodes) == 0 {
		return nil, fmt.Errorf("graph has no nodes")
	}

	// Delegate to executor
	return s.executor.Execute(graph.Nodes, graph.Edges, inputData)
}

func (s *GraphExecutionService) ProcessNode(
	ctx map[string]interface{},
	node *entities.Node,
) (string, error) {
	if node == nil {
		return "", fmt.Errorf("node cannot be nil")
	}

	return s.processorRegistry.ProcessNode(ctx, node)
}

// ExecuteFromNodes is a helper method to execute directly from nodes and edges
func (s *GraphExecutionService) ExecuteFromNodes(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	inputData map[string]interface{},
) (map[string]interface{}, error) {
	return s.executor.Execute(nodes, edges, inputData)
}

// Helper method to validation or debugging
func (s *GraphExecutionService) GetInputNode(graph *aggregates.DecisionGraph) (*entities.Node, error) {
	if graph == nil || graph.Nodes == nil {
		return nil, fmt.Errorf("invalid graph")
	}

	for _, node := range graph.Nodes {
		if node.Type == entities.InputNode {
			return node, nil
		}
	}
	return nil, fmt.Errorf("no input node found in graph")
}

// Delegates to the aggregate's Validate method which uses the domain GraphValidator.
func (s *GraphExecutionService) ValidateGraph(graph *aggregates.DecisionGraph) error {
	if graph == nil {
		return fmt.Errorf("graph cannot be nil")
	}

	if len(graph.Nodes) == 0 {
		return fmt.Errorf("graph has no nodes")
	}

	result := graph.Validate()
	if !result.IsValid() {
		return fmt.Errorf("graph validation failed: %s", result.Error())
	}

	return nil
}
