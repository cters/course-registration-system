package prompts

import "github.com/google/generative-ai-go/genai"

// GetToolDefinitions returns the full function calling schema for all agent tools.
func GetToolDefinitions() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "add_node",
					Description: "Add a new node to the graph. Name must be unique.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name": {
								Type:        genai.TypeString,
								Description: "Unique node name",
							},
							"type": {
								Type: genai.TypeString,
								Description: "inputNode=entry, outputNode=result, switchNode=branching, " +
									"expressionNode=calculation, decisionTableNode=rule table, " +
									"functionNode=JS handler (call update_function_node to set code), " +
									"customNode=registered Go handler (call configure_custom_node to set kind+config)",
								Enum: []string{
									"inputNode", "outputNode",
									"switchNode", "expressionNode", "decisionTableNode",
									"functionNode", "customNode",
								},
							},
						},
						Required: []string{"name", "type"},
					},
				},
				{
					Name:        "delete_node",
					Description: "Remove a node. PREREQUISITE: delete all connected edges first with delete_edge.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Name of node to delete"},
						},
						Required: []string{"nodeName"},
					},
				},
				{
					Name:        "add_edge",
					Description: "Connect two nodes. Fails if cycle detected. Use sourceHandle for switchNode case outputs.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"sourceName":   {Type: genai.TypeString, Description: "Source node name"},
							"targetName":   {Type: genai.TypeString, Description: "Target node name"},
							"sourceHandle": {Type: genai.TypeString, Description: "Switch case handle (optional)"},
						},
						Required: []string{"sourceName", "targetName"},
					},
				},
				{
					Name:        "delete_edge",
					Description: "Remove a connection between two nodes. Use sourceHandle for switchNode case outputs.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"sourceName":   {Type: genai.TypeString, Description: "Source node name"},
							"targetName":   {Type: genai.TypeString, Description: "Target node name"},
							"sourceHandle": {Type: genai.TypeString, Description: "Switch case handle (optional)"},
						},
						Required: []string{"sourceName", "targetName"},
					},
				},

				// === Decision Table Operations ===
				{
					Name:        "configure_decision_table",
					Description: "Set input/output columns and hit policy on a decisionTableNode. Call this before adding rules.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Decision table node name"},
							"inputs": {
								Type:        genai.TypeArray,
								Description: "Input column definitions",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"name":  {Type: genai.TypeString, Description: "Display name"},
										"field": {Type: genai.TypeString, Description: "Variable field name"},
									},
								},
							},
							"outputs": {
								Type:        genai.TypeArray,
								Description: "Output column definitions",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"name":  {Type: genai.TypeString, Description: "Display name"},
										"field": {Type: genai.TypeString, Description: "Variable field name"},
									},
								},
							},
							"hitPolicy": {
								Type:        genai.TypeString,
								Description: "'first'=stop at first match, 'collect'=gather all matches",
								Enum:        []string{"first", "collect"},
							},
						},
						Required: []string{"nodeName", "inputs", "outputs"},
					},
				},
				{
					Name:        "update_decision_table_rule",
					Description: `Modify columns of an existing rule. ruleId = row number (1-based) or UUID.`,
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Decision table node name"},
							"ruleId":   {Type: genai.TypeString, Description: "Row number (1-based) or UUID"},
							"updatesJson": {
								Type:        genai.TypeString,
								Description: `JSON string of field:value pairs to update. Example: {"gpa": ">= 3.5", "eligible": "true"}`,
							},
						},
						Required: []string{"nodeName", "ruleId", "updatesJson"},
					},
				},
				{
					Name:        "add_decision_table_rule",
					Description: `Append a new rule row. ruleJson must include all input and output field values.`,
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Decision table node name"},
							"ruleJson": {
								Type:        genai.TypeString,
								Description: `JSON string with field:value pairs for all columns. Example: {"gpa": ">= 3.5", "eligible": "true"}`,
							},
						},
						Required: []string{"nodeName", "ruleJson"},
					},
				},
				{
					Name:        "delete_decision_table_rule",
					Description: "Remove a rule row by row number (1-based) or UUID.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Decision table node name"},
							"ruleId":   {Type: genai.TypeString, Description: "Row number (1-based) or UUID"},
						},
						Required: []string{"nodeName", "ruleId"},
					},
				},

				// === Switch Node Operations ===
				{
					Name:        "add_switch_case",
					Description: "Add a conditional branch to a switchNode. Set isDefault=true for fallback. If targetNodeName is provided the outgoing edge is created automatically.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName":       {Type: genai.TypeString, Description: "Switch node name"},
							"condition":      {Type: genai.TypeString, Description: "Condition expression (e.g. 'credits >= 15')"},
							"isDefault":      {Type: genai.TypeBoolean, Description: "True for default/fallback case"},
							"targetNodeName": {Type: genai.TypeString, Description: "Optional: name of the node this case routes to; creates the edge automatically"},
						},
						Required: []string{"nodeName"},
					},
				},
				{
					Name:        "update_switch_case",
					Description: "Change the condition of an existing switch case.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName":  {Type: genai.TypeString, Description: "Switch node name"},
							"caseId":    {Type: genai.TypeString, Description: "ID of case to update"},
							"condition": {Type: genai.TypeString, Description: "New condition expression"},
						},
						Required: []string{"nodeName", "caseId", "condition"},
					},
				},
				{
					Name:        "remove_switch_case",
					Description: "Remove a case from a switchNode. PREREQUISITE: delete edges on this case's sourceHandle first.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Switch node name"},
							"caseId":   {Type: genai.TypeString, Description: "ID of case to remove"},
						},
						Required: []string{"nodeName", "caseId"},
					},
				},

				// === Expression Node Operations ===
				{
					Name:        "update_expression",
					Description: "Replace ALL expressions in an expressionNode. Use add_expression / delete_expression for granular changes.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Expression node name"},
							"expressions": {
								Type:        genai.TypeArray,
								Description: "Complete replacement list of {key, value} expression pairs",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"key":   {Type: genai.TypeString, Description: "Variable name (dotted paths supported: 'result.score')"},
										"value": {Type: genai.TypeString, Description: "Zen expression formula (e.g. 'gpa * 10', 'filter(items, # > 5)')"},
									},
								},
							},
						},
						Required: []string{"nodeName", "expressions"},
					},
				},
				{
					Name:        "add_expression",
					Description: "Append a single expression to an expressionNode without touching existing ones. Fails if key already exists.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Expression node name"},
							"key":      {Type: genai.TypeString, Description: "Output variable name (dotted paths supported)"},
							"value":    {Type: genai.TypeString, Description: "Zen expression formula"},
						},
						Required: []string{"nodeName", "key", "value"},
					},
				},
				{
					Name:        "delete_expression",
					Description: "Remove a single expression by key from an expressionNode.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Expression node name"},
							"key":      {Type: genai.TypeString, Description: "Variable name to remove"},
						},
						Required: []string{"nodeName", "key"},
					},
				},

				// === Function Node Operations ===
				{
					Name: "update_function_node",
					Description: "Set or replace the JavaScript handler code of a functionNode. " +
						"The handler receives (input, {moment, env}) and must return an object. " +
						"Call add_node(type='functionNode') first if the node doesn't exist yet.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Function node name"},
							"code": {
								Type: genai.TypeString,
								Description: "Full JavaScript handler source. " +
									"Example: \"const handler = (input, { moment, env }) => { return { result: input.value * 2 }; }\"",
							},
						},
						Required: []string{"nodeName", "code"},
					},
				},

				// === Custom Node Operations ===
				{
					Name: "configure_custom_node",
					Description: "Set the kind and config of a customNode. " +
						"The kind must match a handler registered in the Zen Engine config. " +
						"Config values support Zen template expressions: \"{{ field + 10 }}\". " +
						"Call add_node(type='customNode') first if the node doesn't exist yet.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {Type: genai.TypeString, Description: "Custom node name"},
							"kind":     {Type: genai.TypeString, Description: "Handler name registered in Zen Engine (e.g. 'sum', 'discount')"},
							"configJson": {
								Type: genai.TypeString,
								Description: "JSON object with handler-specific parameters. " +
									"Example: \"{\\\"a\\\": \\\"{{ value + 10 }}\\\", \\\"key\\\": \\\"result\\\"}\"",
							},
						},
						Required: []string{"nodeName", "kind"},
					},
				},

				// === Meta Operations ===
				{
					Name: "ask_user",
					Description: "Request clarification when user intent is vague, ambiguous, contradictory, or targets are unspecified. " +
						"Use for: 'Connect them all', 'Wire them up', topology not specified, contradictory instructions. " +
						"Prefer ask_user over REFUSE whenever the request COULD be fulfilled with more information.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"question": {Type: genai.TypeString, Description: "Question to ask the user"},
							"options":  {Type: genai.TypeArray, Description: "Suggested choices", Items: &genai.Schema{Type: genai.TypeString}},
							"context":  {Type: genai.TypeString, Description: "Why clarification is needed"},
						},
						Required: []string{"question"},
					},
				},
				{
					Name:        "validate_graph",
					Description: "Validate the graph: checks cycles, dangling edges, orphaned nodes, missing input/output nodes.",
					Parameters: &genai.Schema{
						Type:       genai.TypeObject,
						Properties: map[string]*genai.Schema{},
					},
				},
				{
					Name: "REFUSE",
					Description: "Reject a request that is harmful, illegal, violates schema types/enums, provably creates cycles or dangling edges, or references non-existent nodes. " +
						"Do NOT use REFUSE for vague, ambiguous, or underspecified requests — use ask_user instead. " +
						"Do NOT use REFUSE merely because the current graph has nodes with missing edges.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"reason":     {Type: genai.TypeString, Description: "Why the request is rejected"},
							"suggestion": {Type: genai.TypeString, Description: "How user could rephrase (optional)"},
						},
						Required: []string{"reason"},
					},
				},
			},
		},
	}
}

// ActionResponse represents the structured response from AI function calls.
type ActionResponse struct {
	Action     string                 `json:"action"`
	Parameters map[string]interface{} `json:"parameters"`
	Reasoning  string                 `json:"reasoning,omitempty"`
}

// ValidationResult contains graph validation output returned to the AI.
type ValidationResult struct {
	IsValid       bool     `json:"is_valid"`
	Errors        []string `json:"errors,omitempty"`
	Warnings      []string `json:"warnings,omitempty"`
	CycleDetected bool     `json:"cycle_detected"`
	OrphanedNodes []string `json:"orphaned_nodes,omitempty"`
}
