package validation

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// nodeColor represents DFS traversal state for cycle detection
type nodeColor int

const (
	white nodeColor = iota // not visited
	gray                   // currently in DFS path (being processed)
	black                  // fully processed (all descendants visited)
)

// CycleDetector detects cycles in a directed graph using DFS.
type CycleDetector struct{}

func NewCycleDetector() *CycleDetector {
	return &CycleDetector{}
}

func (d *CycleDetector) Detect(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
) *ValidationResult {
	result := NewValidationResult()

	if len(nodes) == 0 {
		return result
	}

	// Phase 1: detect self-loops (fast, O(E))
	d.detectSelfLoops(edges, result)

	// Phase 2: detect general cycles via DFS (O(V+E))
	adjacency := buildAdjacencyList(edges)
	d.detectCyclesDFS(nodes, adjacency, result)

	return result
}

// detectSelfLoops checks for edges where source == target
func (d *CycleDetector) detectSelfLoops(edges []entities.Edge, result *ValidationResult) {
	for _, edge := range edges {
		if edge.SourceID == edge.TargetID {
			result.AddError(
				CodeSelfLoop,
				fmt.Sprintf("node '%s' has a self-referential edge", edge.SourceID),
				[]string{edge.SourceID},
			)
		}
	}
}

// detectCyclesDFS runs DFS from every unvisited node to find back-edges
func (d *CycleDetector) detectCyclesDFS(
	nodes map[string]*entities.Node,
	adjacency map[string][]string,
	result *ValidationResult,
) {
	color := make(map[string]nodeColor, len(nodes))
	for id := range nodes {
		color[id] = white
	}

	for nodeID := range nodes {
		if color[nodeID] == white {
			d.dfsVisit(nodeID, color, adjacency, result)
		}
	}
}

// dfsVisit processes a single node in the DFS traversal.
func (d *CycleDetector) dfsVisit(
	nodeID string,
	color map[string]nodeColor,
	adjacency map[string][]string,
	result *ValidationResult,
) {
	color[nodeID] = gray

	for _, neighbor := range adjacency[nodeID] {
		if nodeID == neighbor {
			continue // self-loops already handled
		}

		switch color[neighbor] {
		case gray:
			result.AddError(
				CodeCycleDetected,
				fmt.Sprintf("cycle detected: edge from '%s' to '%s' creates a cycle", nodeID, neighbor),
				[]string{nodeID, neighbor},
			)
		case white:
			d.dfsVisit(neighbor, color, adjacency, result)
		}
	}

	color[nodeID] = black
}

func buildAdjacencyList(edges []entities.Edge) map[string][]string {
	adj := make(map[string][]string)
	for _, edge := range edges {
		adj[edge.SourceID] = append(adj[edge.SourceID], edge.TargetID)
	}
	return adj
}
