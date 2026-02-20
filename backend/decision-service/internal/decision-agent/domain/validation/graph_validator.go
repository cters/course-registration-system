package validation

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

type GraphValidator struct {
	cycleDetector   *CycleDetector
	danglingDetector *DanglingEdgeDetector
}

func NewGraphValidator() *GraphValidator {
	return &GraphValidator{
		cycleDetector:   NewCycleDetector(),
		danglingDetector: NewDanglingEdgeDetector(),
	}
}

func (v *GraphValidator) Validate(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
) *ValidationResult {
	result := NewValidationResult()

	// 1. Structural checks (required nodes, orphans)
	v.validateRequiredNodes(nodes, result)
	v.detectOrphanedNodes(nodes, edges, result)
	v.detectUnreachableNodes(nodes, edges, result)

	// 2. Edge checks (dangling references, duplicates)
	danglingResult := v.danglingDetector.Detect(nodes, edges)
	result.Merge(danglingResult)

	// 3. Topology checks (cycles, self-loops)
	cycleResult := v.cycleDetector.Detect(nodes, edges)
	result.Merge(cycleResult)

	return result
}

// ValidateStructural runs lightweight checks: only cycles and dangling edges.
func (v *GraphValidator) ValidateStructural(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
) *ValidationResult {
	result := NewValidationResult()

	// Only check dangling edges and cycles
	danglingResult := v.danglingDetector.Detect(nodes, edges)
	result.Merge(danglingResult)

	cycleResult := v.cycleDetector.Detect(nodes, edges)
	result.Merge(cycleResult)

	return result
}

// This is used as a pre-check before AddEdge to fail fast.
func (v *GraphValidator) WouldCreateCycle(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	sourceID, targetID string,
) bool {
	if sourceID == targetID {
		return true
	}

	// Temporarily add the prospective edge
	prospectiveEdges := make([]entities.Edge, len(edges), len(edges)+1)
	copy(prospectiveEdges, edges)
	prospectiveEdges = append(prospectiveEdges, entities.Edge{
		ID:       sourceID + "->" + targetID,
		SourceID: sourceID,
		TargetID: targetID,
	})

	// Run cycle detection on the augmented graph
	cycleResult := v.cycleDetector.Detect(nodes, prospectiveEdges)
	return !cycleResult.IsValid()
}

// validateRequiredNodes ensures the graph has at least one input and one output node
func (v *GraphValidator) validateRequiredNodes(
	nodes map[string]*entities.Node,
	result *ValidationResult,
) {
	hasInput := false
	hasOutput := false

	for _, node := range nodes {
		switch node.Type {
		case entities.InputNode:
			hasInput = true
		case entities.OutputNode:
			hasOutput = true
		}
	}

	if !hasInput {
		result.AddError(
			CodeMissingInputNode,
			"graph must have at least one input node",
			nil,
		)
	}

	if !hasOutput {
		result.AddError(
			CodeMissingOutputNode,
			"graph must have at least one output node",
			nil,
		)
	}
}

func (v *GraphValidator) detectOrphanedNodes(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	result *ValidationResult,
) {
	if len(nodes) <= 1 {
		return
	}

	connected := make(map[string]bool, len(nodes))
	for _, edge := range edges {
		connected[edge.SourceID] = true
		connected[edge.TargetID] = true
	}

	for id, node := range nodes {
		if connected[id] {
			continue
		}

		// Node has zero edges → orphaned
		result.AddError(
			CodeOrphanedNode,
			fmt.Sprintf("node '%s' (%s) has no connections", node.Name, node.Type),
			[]string{id},
		)
	}
}

func (v *GraphValidator) detectUnreachableNodes(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	result *ValidationResult,
) {
	if len(nodes) == 0 {
		return
	}

	// Find all input nodes as BFS starting points
	var startNodes []string
	for id, node := range nodes {
		if node.Type == entities.InputNode {
			startNodes = append(startNodes, id)
		}
	}

	if len(startNodes) == 0 {
		return // no input nodes; already reported by validateRequiredNodes
	}

	// BFS from all input nodes
	reachable := v.bfsReachable(startNodes, edges)

	// Any node not in reachable set is unreachable
	for id, node := range nodes {
		if node.Type == entities.InputNode {
			continue // input nodes are trivially reachable
		}

		if !reachable[id] {
			result.AddError(
				CodeUnreachableNode,
				fmt.Sprintf("node '%s' (%s) is not reachable from any input node", node.Name, node.Type),
				[]string{id},
			)
		}
	}
}

// bfsReachable performs BFS from the given start nodes and returns
// all reachable node IDs
func (v *GraphValidator) bfsReachable(
	startNodes []string,
	edges []entities.Edge,
) map[string]bool {
	adjacency := buildAdjacencyList(edges)
	visited := make(map[string]bool)
	queue := make([]string, 0, len(startNodes))

	for _, start := range startNodes {
		visited[start] = true
		queue = append(queue, start)
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range adjacency[current] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return visited
}
