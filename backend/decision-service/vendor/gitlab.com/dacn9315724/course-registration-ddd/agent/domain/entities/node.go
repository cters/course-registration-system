package entities

// Position represents the visual position of a node in the graph editor
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// NodeType defines the type of decision node
type NodeType string

const (
	InputNode         NodeType = "inputNode"
	OutputNode        NodeType = "outputNode"
	SwitchNode        NodeType = "switchNode"
	DecisionTableNode NodeType = "decisionTableNode"
	ExpressionNode    NodeType = "expressionNode"
)

// Node represents a single node in the decision graph
type Node struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     NodeType               `json:"type"`
	Position Position               `json:"position"`
	Content  map[string]interface{} `json:"content"`
}
