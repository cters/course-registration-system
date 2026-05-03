package validation

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// DanglingEdgeDetector finds edges that reference non-existent nodes.
type DanglingEdgeDetector struct{}

func NewDanglingEdgeDetector() *DanglingEdgeDetector {
	return &DanglingEdgeDetector{}
}

// Detect scans all edges and reports dangling references and duplicates.
func (d *DanglingEdgeDetector) Detect(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
) *ValidationResult {
	result := NewValidationResult()

	if len(edges) == 0 {
		return result
	}

	d.detectDanglingReferences(nodes, edges, result)
	d.detectDuplicateEdges(edges, result)

	return result
}

// detectDanglingReferences checks if every edge's source and target exist in nodes
func (d *DanglingEdgeDetector) detectDanglingReferences(
	nodes map[string]*entities.Node,
	edges []entities.Edge,
	result *ValidationResult,
) {
	for _, edge := range edges {
		if _, exists := nodes[edge.SourceID]; !exists {
			result.AddError(
				CodeDanglingEdgeSource,
				fmt.Sprintf("edge '%s' references non-existent source node '%s'",
					edge.ID, edge.SourceID),
				[]string{edge.SourceID},
			)
		}

		if _, exists := nodes[edge.TargetID]; !exists {
			result.AddError(
				CodeDanglingEdgeTarget,
				fmt.Sprintf("edge '%s' references non-existent target node '%s'",
					edge.ID, edge.TargetID),
				[]string{edge.TargetID},
			)
		}
	}
}

// detectDuplicateEdges checks for multiple edges between the same source-target pair
func (d *DanglingEdgeDetector) detectDuplicateEdges(
	edges []entities.Edge,
	result *ValidationResult,
) {
	type edgeKey struct {
		source string
		target string
	}

	seen := make(map[edgeKey]string) // edgeKey -> first edge ID

	for _, edge := range edges {
		key := edgeKey{source: edge.SourceID, target: edge.TargetID}

		if firstID, exists := seen[key]; exists {
			result.AddError(
				CodeDuplicateEdge,
				fmt.Sprintf("duplicate edge from '%s' to '%s' (first: '%s', duplicate: '%s')",
					edge.SourceID, edge.TargetID, firstID, edge.ID),
				nil,
			)
		} else {
			seen[key] = edge.ID
		}
	}
}
