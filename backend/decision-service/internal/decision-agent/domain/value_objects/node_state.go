package value_objects

// NodeState represents the state of a node during graph traversal
// Used for cycle detection algorithms (DFS)
type NodeState int

const (
	White NodeState = iota // Not visited
	Gray                   // Being processed
	Black                  // Completely processed
)
