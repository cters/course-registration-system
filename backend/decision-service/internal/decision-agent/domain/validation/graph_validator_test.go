package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// ============================================================
// Test Helpers (Factory Pattern from testing-patterns skill)
// ============================================================

func newTestNode(id, name string, nodeType entities.NodeType) *entities.Node {
	return &entities.Node{
		ID:   id,
		Name: name,
		Type: nodeType,
	}
}

func newTestEdge(sourceID, targetID string) entities.Edge {
	return entities.Edge{
		ID:       sourceID + "->" + targetID,
		SourceID: sourceID,
		TargetID: targetID,
	}
}

func newTestEdgeWithHandle(sourceID, targetID, handle string) entities.Edge {
	return entities.Edge{
		ID:           sourceID + "->" + targetID,
		SourceID:     sourceID,
		TargetID:     targetID,
		SourceHandle: &handle,
	}
}

// buildLinearGraph creates: input -> expr -> output
func buildLinearGraph() (map[string]*entities.Node, []entities.Edge) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "request", entities.InputNode),
		"n2": newTestNode("n2", "calc", entities.ExpressionNode),
		"n3": newTestNode("n3", "result", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "n2"),
		newTestEdge("n2", "n3"),
	}
	return nodes, edges
}

// buildBranchingGraph creates:
//
//	input -> switch -> expr1 -> output
//	              \--> expr2 --/
func buildBranchingGraph() (map[string]*entities.Node, []entities.Edge) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "request", entities.InputNode),
		"n2": newTestNode("n2", "router", entities.SwitchNode),
		"n3": newTestNode("n3", "path_a", entities.ExpressionNode),
		"n4": newTestNode("n4", "path_b", entities.ExpressionNode),
		"n5": newTestNode("n5", "result", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "n2"),
		newTestEdgeWithHandle("n2", "n3", "case_a"),
		newTestEdgeWithHandle("n2", "n4", "case_b"),
		newTestEdge("n3", "n5"),
		newTestEdge("n4", "n5"),
	}
	return nodes, edges
}

// ============================================================
// CycleDetector Tests
// ============================================================

func TestCycleDetector_ValidLinearGraph(t *testing.T) {
	nodes, edges := buildLinearGraph()
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "linear graph should have no cycles")
	assert.Empty(t, result.Errors)
}

func TestCycleDetector_ValidBranchingGraph(t *testing.T) {
	nodes, edges := buildBranchingGraph()
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "branching graph should have no cycles")
}

func TestCycleDetector_SelfLoop(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "request", entities.InputNode),
		"n2": newTestNode("n2", "looper", entities.ExpressionNode),
		"n3": newTestNode("n3", "result", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "n2"),
		newTestEdge("n2", "n2"), // self-loop
		newTestEdge("n2", "n3"),
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid(), "self-loop should be detected as error")
	require.Len(t, result.Errors, 1)
	assert.Equal(t, CodeSelfLoop, result.Errors[0].Code)
	assert.Contains(t, result.Errors[0].NodeIDs, "n2")
}

func TestCycleDetector_SimpleCycle(t *testing.T) {
	// A -> B -> C -> A (cycle)
	nodes := map[string]*entities.Node{
		"a": newTestNode("a", "node_a", entities.ExpressionNode),
		"b": newTestNode("b", "node_b", entities.ExpressionNode),
		"c": newTestNode("c", "node_c", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("a", "b"),
		newTestEdge("b", "c"),
		newTestEdge("c", "a"), // creates cycle
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid(), "simple cycle should be detected")
	hasCycleError := false
	for _, issue := range result.Errors {
		if issue.Code == CodeCycleDetected {
			hasCycleError = true
			break
		}
	}
	assert.True(t, hasCycleError, "should contain CYCLE_DETECTED error code")
}

func TestCycleDetector_ComplexCycleWithBranch(t *testing.T) {
	// input -> switch -> A -> B -> switch (cycle through switch)
	//                 \-> C -> output (valid path)
	nodes := map[string]*entities.Node{
		"input":  newTestNode("input", "req", entities.InputNode),
		"sw":     newTestNode("sw", "switch1", entities.SwitchNode),
		"a":      newTestNode("a", "step_a", entities.ExpressionNode),
		"b":      newTestNode("b", "step_b", entities.ExpressionNode),
		"c":      newTestNode("c", "step_c", entities.ExpressionNode),
		"output": newTestNode("output", "res", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("input", "sw"),
		newTestEdgeWithHandle("sw", "a", "case1"),
		newTestEdge("a", "b"),
		newTestEdge("b", "sw"), // cycle back to switch
		newTestEdgeWithHandle("sw", "c", "case2"),
		newTestEdge("c", "output"),
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid(), "complex cycle should be detected")
}

func TestCycleDetector_EmptyGraph(t *testing.T) {
	nodes := map[string]*entities.Node{}
	edges := []entities.Edge{}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "empty graph should have no cycles")
}

func TestCycleDetector_SingleNodeNoCycle(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "lonely", entities.InputNode),
	}
	edges := []entities.Edge{}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "single node with no edges should have no cycles")
}

func TestCycleDetector_DiamondShapeNoCycle(t *testing.T) {
	// Diamond: A -> B, A -> C, B -> D, C -> D (no cycle, just convergence)
	nodes := map[string]*entities.Node{
		"a": newTestNode("a", "start", entities.InputNode),
		"b": newTestNode("b", "left", entities.ExpressionNode),
		"c": newTestNode("c", "right", entities.ExpressionNode),
		"d": newTestNode("d", "end", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("a", "b"),
		newTestEdge("a", "c"),
		newTestEdge("b", "d"),
		newTestEdge("c", "d"),
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "diamond shape is NOT a cycle")
}

func TestCycleDetector_MultipleSelfLoops(t *testing.T) {
	nodes := map[string]*entities.Node{
		"a": newTestNode("a", "loop_a", entities.ExpressionNode),
		"b": newTestNode("b", "loop_b", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("a", "a"),
		newTestEdge("b", "b"),
		newTestEdge("a", "b"),
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	selfLoopCount := 0
	for _, issue := range result.Errors {
		if issue.Code == CodeSelfLoop {
			selfLoopCount++
		}
	}
	assert.Equal(t, 2, selfLoopCount, "should detect both self-loops")
}

func TestCycleDetector_DisconnectedComponentsWithCycle(t *testing.T) {
	// Component 1: a -> b (no cycle)
	// Component 2: c -> d -> c (cycle)
	nodes := map[string]*entities.Node{
		"a": newTestNode("a", "comp1_a", entities.InputNode),
		"b": newTestNode("b", "comp1_b", entities.OutputNode),
		"c": newTestNode("c", "comp2_c", entities.ExpressionNode),
		"d": newTestNode("d", "comp2_d", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("a", "b"),
		newTestEdge("c", "d"),
		newTestEdge("d", "c"), // cycle in component 2
	}
	detector := NewCycleDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid(), "should detect cycle in disconnected component")
}

// ============================================================
// DanglingEdgeDetector Tests
// ============================================================

func TestDanglingEdgeDetector_ValidGraph(t *testing.T) {
	nodes, edges := buildLinearGraph()
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "valid graph should have no dangling edges")
}

func TestDanglingEdgeDetector_MissingSourceNode(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n2": newTestNode("n2", "target", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("missing_node", "n2"), // source doesn't exist
	}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid())
	require.Len(t, result.Errors, 1)
	assert.Equal(t, CodeDanglingEdgeSource, result.Errors[0].Code)
	assert.Contains(t, result.Errors[0].NodeIDs, "missing_node")
}

func TestDanglingEdgeDetector_MissingTargetNode(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "source", entities.InputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "ghost_node"), // target doesn't exist
	}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid())
	require.Len(t, result.Errors, 1)
	assert.Equal(t, CodeDanglingEdgeTarget, result.Errors[0].Code)
}

func TestDanglingEdgeDetector_BothSourceAndTargetMissing(t *testing.T) {
	nodes := map[string]*entities.Node{}
	edges := []entities.Edge{
		newTestEdge("phantom_a", "phantom_b"),
	}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid())
	assert.GreaterOrEqual(t, len(result.Errors), 1, "should detect at least one dangling edge")
}

func TestDanglingEdgeDetector_DuplicateEdges(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "from", entities.InputNode),
		"n2": newTestNode("n2", "to", entities.OutputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "n2"),
		{ID: "n1->n2_dup", SourceID: "n1", TargetID: "n2"}, // duplicate
	}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	hasDuplicate := false
	for _, err := range result.Errors {
		if err.Code == CodeDuplicateEdge {
			hasDuplicate = true
			break
		}
	}
	assert.True(t, hasDuplicate, "should detect duplicate edges")
}

func TestDanglingEdgeDetector_MultipleDanglingEdges(t *testing.T) {
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "existing", entities.InputNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "gone_a"),
		newTestEdge("gone_b", "n1"),
		newTestEdge("gone_c", "gone_d"),
	}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, !result.IsValid())
	assert.GreaterOrEqual(t, len(result.Errors), 3,
		"should detect all dangling edges")
}

func TestDanglingEdgeDetector_EmptyGraph(t *testing.T) {
	nodes := map[string]*entities.Node{}
	edges := []entities.Edge{}
	detector := NewDanglingEdgeDetector()

	result := detector.Detect(nodes, edges)

	assert.True(t, result.IsValid(), "empty graph should have no dangling edges")
}

// ============================================================
// GraphValidator Integration Tests
// ============================================================

func TestGraphValidator_ValidLinearGraph(t *testing.T) {
	nodes, edges := buildLinearGraph()
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	assert.True(t, result.IsValid(), "valid linear graph should pass all checks")
	assert.Empty(t, result.Errors)
}

func TestGraphValidator_ValidBranchingGraph(t *testing.T) {
	nodes, edges := buildBranchingGraph()
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	assert.True(t, result.IsValid(), "valid branching graph should pass all checks")
}

func TestGraphValidator_DetectsCycleAndDangling(t *testing.T) {
	// Graph with both a cycle AND a dangling edge
	nodes := map[string]*entities.Node{
		"a": newTestNode("a", "node_a", entities.ExpressionNode),
		"b": newTestNode("b", "node_b", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("a", "b"),
		newTestEdge("b", "a"),         // cycle
		newTestEdge("a", "no_target"), // dangling
	}
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	assert.True(t, !result.IsValid())

	codes := map[string]bool{}
	for _, issue := range result.Errors {
		codes[issue.Code] = true
	}
	assert.True(t, codes[CodeCycleDetected], "should detect cycle")
	assert.True(t, codes[CodeDanglingEdgeTarget], "should detect dangling edge")
}

func TestGraphValidator_MissingRequiredNodes(t *testing.T) {
	// Graph with no input or output nodes
	nodes := map[string]*entities.Node{
		"n1": newTestNode("n1", "lonely", entities.ExpressionNode),
	}
	edges := []entities.Edge{}
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	codes := map[string]bool{}
	for _, issue := range result.Errors {
		codes[issue.Code] = true
	}
	assert.True(t, codes[CodeMissingInputNode], "should detect missing input node")
	assert.True(t, codes[CodeMissingOutputNode], "should detect missing output node")
}

func TestGraphValidator_OrphanedNodes(t *testing.T) {
	// Graph with orphaned node (not connected to any edge)
	nodes := map[string]*entities.Node{
		"n1":      newTestNode("n1", "request", entities.InputNode),
		"n2":      newTestNode("n2", "result", entities.OutputNode),
		"orphan":  newTestNode("orphan", "forgotten", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("n1", "n2"),
		// "orphan" has no edges
	}
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	hasOrphan := false
	for _, issue := range result.Errors {
		if issue.Code == CodeOrphanedNode {
			hasOrphan = true
			assert.Contains(t, issue.NodeIDs, "orphan")
			break
		}
	}
	assert.True(t, hasOrphan, "should detect orphaned node")
}

func TestGraphValidator_EmptyGraph(t *testing.T) {
	nodes := map[string]*entities.Node{}
	edges := []entities.Edge{}
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	// Empty graph: no nodes = missing input/output but no cycles or dangling
	assert.True(t, !result.IsValid(), "empty graph should fail required node check")
}

func TestGraphValidator_WouldCreateCycle(t *testing.T) {
	nodes, edges := buildLinearGraph()
	validator := NewGraphValidator()

	// Attempting to add an edge from output -> input (would create cycle)
	wouldCycle := validator.WouldCreateCycle(nodes, edges, "n3", "n1")
	assert.True(t, wouldCycle, "n3->n1 should create a cycle in linear graph")

	// Attempting to add an edge that wouldn't create cycle
	noCycle := validator.WouldCreateCycle(nodes, edges, "n1", "n3")
	assert.False(t, noCycle, "n1->n3 already exists, adding duplicate is not a cycle concern here")
}

func TestGraphValidator_UnreachableNode(t *testing.T) {
	// Node exists and has edges but is not reachable from input
	nodes := map[string]*entities.Node{
		"input":       newTestNode("input", "request", entities.InputNode),
		"output":      newTestNode("output", "result", entities.OutputNode),
		"unreachable": newTestNode("unreachable", "island", entities.ExpressionNode),
		"also_island": newTestNode("also_island", "island2", entities.ExpressionNode),
	}
	edges := []entities.Edge{
		newTestEdge("input", "output"),
		newTestEdge("unreachable", "also_island"), // connected to each other but not to input
	}
	validator := NewGraphValidator()

	result := validator.Validate(nodes, edges)

	hasUnreachable := false
	for _, issue := range result.Errors {
		if issue.Code == CodeUnreachableNode {
			hasUnreachable = true
			break
		}
	}
	assert.True(t, hasUnreachable, "should detect unreachable nodes")
}
