package aggregates

import (
	"encoding/json"
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/validation"
)

// DecisionGraph is the root aggregate for a decision flow graph.
type DecisionGraph struct {
	Nodes map[string]*entities.Node
	Edges []entities.Edge
}

type graphJSONDTO struct {
	Nodes []*entities.Node `json:"nodes"`
	Edges []entities.Edge  `json:"edges"`
}

// NewDecisionGraphFromJSON deserializes a DecisionGraph from raw JSON.
func NewDecisionGraphFromJSON(data []byte) (*DecisionGraph, error) {
	if len(data) == 0 {
		return &DecisionGraph{
			Nodes: make(map[string]*entities.Node),
			Edges: []entities.Edge{},
		}, nil
	}

	var dto graphJSONDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return nil, fmt.Errorf("failed to unmarshal graph json: %w", err)
	}

	nodeMap := make(map[string]*entities.Node)
	for _, node := range dto.Nodes {
		nodeMap[node.ID] = node
	}

	return &DecisionGraph{
		Nodes: nodeMap,
		Edges: dto.Edges,
	}, nil
}

// ToJSON serializes the DecisionGraph to JSON.
func (g *DecisionGraph) ToJSON() ([]byte, error) {
	nodesSlice := make([]*entities.Node, 0, len(g.Nodes))
	for _, node := range g.Nodes {
		nodesSlice = append(nodesSlice, node)
	}

	dto := graphJSONDTO{
		Nodes: nodesSlice,
		Edges: g.Edges,
	}

	return json.Marshal(dto)
}

// Validate runs all graph validation checks.
func (g *DecisionGraph) Validate() *validation.ValidationResult {
	validator := validation.NewGraphValidator()
	return validator.Validate(g.Nodes, g.Edges)
}

// ValidateStructural runs lightweight checks (cycles + dangling edges only).
// Use for intermediate states where orphaned nodes are expected.
func (g *DecisionGraph) ValidateStructural() *validation.ValidationResult {
	validator := validation.NewGraphValidator()
	return validator.ValidateStructural(g.Nodes, g.Edges)
}

// AddNode adds a node to the graph, enforcing uniqueness of ID and Name.
func (g *DecisionGraph) AddNode(newNode *entities.Node) error {
	if g.Nodes == nil {
		g.Nodes = make(map[string]*entities.Node)
	}
	if _, exists := g.Nodes[newNode.ID]; exists {
		return errors.New("node ID already exists")
	}
	for _, existingNode := range g.Nodes {
		if existingNode.Name == newNode.Name {
			return errors.New("node name must be unique: " + newNode.Name)
		}
	}
	g.Nodes[newNode.ID] = newNode
	return nil
}

// AddEdge adds a directed edge between two existing nodes, rejecting cycles.
// For switchNode sources, sourceHandle distinguishes multiple edges to the same target.
func (g *DecisionGraph) AddEdge(sourceID, targetID string, sourceHandle *string) error {
	if sourceID == targetID {
		return errors.New("cannot create self-referential edge")
	}

	if _, ok := g.Nodes[sourceID]; !ok {
		return errors.New("source node does not exist")
	}
	if _, ok := g.Nodes[targetID]; !ok {
		return errors.New("target node does not exist")
	}

	for _, edge := range g.Edges {
		if edge.SourceID == sourceID && edge.TargetID == targetID {
			if (sourceHandle == nil && edge.SourceHandle == nil) ||
				(sourceHandle != nil && edge.SourceHandle != nil && *sourceHandle == *edge.SourceHandle) {
				return errors.New("edge already exists between these nodes")
			}
		}
	}

	validator := validation.NewGraphValidator()
	if validator.WouldCreateCycle(g.Nodes, g.Edges, sourceID, targetID) {
		return errors.New("adding this edge would create a cycle")
	}

	id := sourceID + "->" + targetID
	if sourceHandle != nil {
		id = sourceID + "->" + targetID + ":" + *sourceHandle
	}
	newEdge := entities.Edge{
		ID:           id,
		SourceID:     sourceID,
		TargetID:     targetID,
		SourceHandle: sourceHandle,
	}
	g.Edges = append(g.Edges, newEdge)
	return nil
}

// GetInputNode returns the first inputNode found, or an error if none exists.
func (g *DecisionGraph) GetInputNode() (*entities.Node, error) {
	for _, node := range g.Nodes {
		if node.Type == entities.InputNode {
			return node, nil
		}
	}
	return nil, errors.New("input node not found in decision graph")
}

// GetOutgoingEdges returns all edges whose source is nodeID.
func (g *DecisionGraph) GetOutgoingEdges(nodeID string) []entities.Edge {
	var outgoing []entities.Edge
	for _, edge := range g.Edges {
		if edge.SourceID == nodeID {
			outgoing = append(outgoing, edge)
		}
	}
	return outgoing
}

// GetEdgeForSwitchResult returns the outgoing edge matching a specific sourceHandle.
func (g *DecisionGraph) GetEdgeForSwitchResult(nodeID, statementID string) (*entities.Edge, error) {
	for _, edge := range g.GetOutgoingEdges(nodeID) {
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
