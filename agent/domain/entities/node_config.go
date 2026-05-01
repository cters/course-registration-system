package entities

// SwitchStatement represents a single condition in a switch node
type SwitchStatement struct {
	ID        string `json:"id"`
	Condition string `json:"condition"`
	IsDefault bool   `json:"isDefault"`
}

// SwitchConfig defines the configuration for a switch node
type SwitchConfig struct {
	HitPolicy  string            `json:"hitPolicy"`
	Statements []SwitchStatement `json:"statements"`
}

// TableInput represents an input column in a decision table
type TableInput struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Field string `json:"field"`
}

// TableOutput represents an output column in a decision table
type TableOutput struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Field string `json:"field"`
}

// TableConfig defines the configuration for a decision table node
type TableConfig struct {
	HitPolicy string              `json:"hitPolicy"`
	Inputs    []TableInput        `json:"inputs"`
	Outputs   []TableOutput       `json:"outputs"`
	Rules     []map[string]string `json:"rules"`
}

// Expression represents a single expression calculation
type Expression struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ExpressionConfig defines the configuration for an expression node
type ExpressionConfig struct {
	Expressions   []Expression `json:"expressions"`
	PassThrough   bool         `json:"passThrough"`
	ExecutionMode string       `json:"executionMode"`
}

// EmptyConfig is used for Input/Output nodes
type EmptyConfig struct {
	Schema string `json:"schema,omitempty"`
}

// CustomNodeContent defines the configuration for a customNode.
// Kind identifies the registered Go handler; Config is handler-specific.
type CustomNodeContent struct {
	Kind   string                 `json:"kind"`
	Config map[string]interface{} `json:"config"`
}
