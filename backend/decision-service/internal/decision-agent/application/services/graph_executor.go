package services

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/processors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// GraphExecutor is responsible for executing a decision graph
// It orchestrates node processing and graph traversal
type GraphExecutor struct {
	processorRegistry *processors.ProcessorRegistry
}

// NewGraphExecutor creates a new graph executor with dependency injection
func NewGraphExecutor(registry *processors.ProcessorRegistry) *GraphExecutor {
	return &GraphExecutor{
		processorRegistry: registry,
	}
}

// NewDefaultGraphExecutor creates a graph executor with default processor registry
func NewDefaultGraphExecutor() *GraphExecutor {
	return &GraphExecutor{
		processorRegistry: processors.DefaultRegistry,
	}
}

// Execute runs the decision graph from input to output node
// It takes the graph structure and input data, returns the final context
func (e *GraphExecutor) Execute(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	inputData map[string]interface{},
) (map[string]interface{}, error) {
	// Find input node
	currentNode, err := e.getInputNode(nodes)
	if err != nil {
		return nil, err
	}

	// Initialize execution context with input data
	ctx := make(map[string]interface{})
	for k, v := range inputData {
		ctx[k] = v
	}

	// Execute graph traversal
	for {
		// Process current node
		resultID, err := e.processorRegistry.ProcessNode(ctx, currentNode)
		if err != nil {
			return nil, err
		}

		// Check if we reached output node
		if currentNode.Type == entities.OutputNode {
			return ctx, nil
		}

		// Find next node to traverse
		nextEdge, err := e.getNextEdge(currentNode, resultID, edges)
		if err != nil {
			return nil, err
		}

		// Move to next node
		targetNode, exists := nodes[nextEdge.TargetID]
		if !exists {
			return nil, fmt.Errorf("target node %s does not exist", nextEdge.TargetID)
		}
		currentNode = targetNode
	}
}

// getInputNode finds the input node in the graph
func (e *GraphExecutor) getInputNode(nodes map[string]*entities.Node) (*entities.Node, error) {
	for _, node := range nodes {
		if node.Type == entities.InputNode {
			return node, nil
		}
	}
	return nil, fmt.Errorf("no input node found in graph")
}

// getNextEdge determines the next edge to follow based on node type and result
func (e *GraphExecutor) getNextEdge(
	currentNode *entities.Node,
	resultID string,
	edges []entities.Edge,
) (*entities.Edge, error) {
	if currentNode.Type == entities.SwitchNode {
		// For switch nodes, find edge matching the statement ID
		return e.getEdgeForSwitchResult(currentNode.ID, resultID, edges)
	}

	// For other nodes, take the first outgoing edge
	outgoing := e.getOutgoingEdges(currentNode.ID, edges)
	if len(outgoing) == 0 {
		return nil, fmt.Errorf("dead end at node %s (not an output node)", currentNode.ID)
	}
	return &outgoing[0], nil
}

// getOutgoingEdges finds all edges leaving a node
func (e *GraphExecutor) getOutgoingEdges(nodeID string, edges []entities.Edge) []entities.Edge {
	var outgoing []entities.Edge
	for _, edge := range edges {
		if edge.SourceID == nodeID {
			outgoing = append(outgoing, edge)
		}
	}
	return outgoing
}

// getEdgeForSwitchResult finds the edge corresponding to a switch statement result
func (e *GraphExecutor) getEdgeForSwitchResult(
	nodeID, statementID string,
	edges []entities.Edge,
) (*entities.Edge, error) {
	outgoingEdges := e.getOutgoingEdges(nodeID, edges)

	for _, edge := range outgoingEdges {
		if edge.SourceHandle != nil && *edge.SourceHandle == statementID {
			e := edge
			return &e, nil
		}
	}

	return nil, fmt.Errorf(
		"no outgoing edge found for switch node %s with statement %s",
		nodeID, statementID,
	)
}
