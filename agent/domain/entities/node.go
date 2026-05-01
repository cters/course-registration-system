package entities

import "encoding/json"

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
	// FunctionNode executes a JavaScript handler. Content is a raw JS string.
	FunctionNode NodeType = "functionNode"
	// CustomNode delegates to a registered Go handler. Content is {kind, config}.
	CustomNode NodeType = "customNode"
)

// Node represents a single node in the decision graph.
// Content is json.RawMessage to support all Zen Engine node types:
//   - decisionTableNode / expressionNode / switchNode: JSON object
//   - functionNode: JSON-encoded JS string  ("const handler = ...")
//   - customNode: JSON object {kind, config}
//   - inputNode / outputNode: null or omitted
type Node struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Type     NodeType        `json:"type"`
	Position Position        `json:"position"`
	Content  json.RawMessage `json:"content,omitempty"`
}
