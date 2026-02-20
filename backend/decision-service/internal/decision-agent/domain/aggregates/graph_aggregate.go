package aggregates

import (
	"encoding/json"
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/validation"
)

type graphJSONDTO struct {
	Nodes []*entities.Node `json:"nodes"`
	Edges []entities.Edge  `json:"edges"`
}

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

type DecisionGraph struct {
	Nodes map[string]*entities.Node
	Edges []entities.Edge
}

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

func (g *DecisionGraph) AddEdge(sourceID, targetID string) error {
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
			return errors.New("edge already exists between these nodes")
		}
	}

	// Cycle Detection via GraphValidator
	validator := validation.NewGraphValidator()
	if validator.WouldCreateCycle(g.Nodes, g.Edges, sourceID, targetID) {
		return errors.New("adding this edge would create a cycle")
	}

	newEdge := entities.Edge{
		ID:       sourceID + "->" + targetID,
		SourceID: sourceID,
		TargetID: targetID,
	}
	g.Edges = append(g.Edges, newEdge)
	return nil
}

func (g *DecisionGraph) GetInputNode() (*entities.Node, error) {
    for _, node := range g.Nodes {
        if node.Type == "inputNode" {
            return node, nil
        }
    }

    return nil, errors.New("input node not found in decision graph")
}

func (g *DecisionGraph) GetOutgoingEdges(nodeID string) []entities.Edge {
    var outgoing []entities.Edge

    for _, edge := range g.Edges {
        if edge.SourceID == nodeID {
            outgoing = append(outgoing, edge)
        }
    }

    return outgoing
}

func (g *DecisionGraph) GetEdgeForSwitchResult(
    nodeID, statementID string,
) (*entities.Edge, error) {

    outgoingEdges := g.GetOutgoingEdges(nodeID)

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
