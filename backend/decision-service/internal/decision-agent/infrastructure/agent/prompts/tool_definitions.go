package prompts

import "github.com/google/generative-ai-go/genai"

func GetToolDefinitions() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "add_node",
					Description: "Add a new node to the decision graph. Use when user wants to create a new processing step. The node name must be unique within the graph. Returns the created node ID. Fails if name already exists.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name": {
								Type:        genai.TypeString,
								Description: "Unique human-readable name for the node. Must not conflict with existing node names in the graph.",
							},
							"type": {
								Type:        genai.TypeString,
								Description: "The functional type of the node. inputNode=entry point, outputNode=result, switchNode=conditional branching, expressionNode=calculation, decisionTableNode=rule table.",
								Enum:        []string{"inputNode", "outputNode", "switchNode", "expressionNode", "decisionTableNode"},
							},
							"position": {
								Type:        genai.TypeObject,
								Description: "Visual position in graph editor (optional)",
								Properties: map[string]*genai.Schema{
									"x": {Type: genai.TypeNumber},
									"y": {Type: genai.TypeNumber},
								},
							},
						},
						Required: []string{"name", "type"},
					},
				},
				{
					Name:        "delete_node",
					Description: "Remove a node from the graph. PREREQUISITE: all edges connected to this node must be deleted first using delete_edge. Fails if any edge references this node.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the node to delete",
							},
						},
						Required: []string{"nodeName"},
					},
				},
				{
					Name:        "add_edge",
					Description: "Create a directed connection from source to target node. Both nodes must exist. Automatically validates against cycles — fails if the edge would create a circular dependency. For switchNode sources, use sourceHandle to specify which case output.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"sourceName": {
								Type:        genai.TypeString,
								Description: "Source node name",
							},
							"targetName": {
								Type:        genai.TypeString,
								Description: "Target node name",
							},
							"sourceHandle": {
								Type:        genai.TypeString,
								Description: "Optional: specific output handle for switch nodes",
							},
						},
						Required: []string{"sourceName", "targetName"},
					},
				},
				{
					Name:        "delete_edge",
					Description: "Remove a directed connection between two nodes. Use before delete_node to clear references. Fails if no edge exists between the specified nodes.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"sourceName": {
								Type:        genai.TypeString,
								Description: "Source node name",
							},
							"targetName": {
								Type:        genai.TypeString,
								Description: "Target node name",
							},
						},
						Required: []string{"sourceName", "targetName"},
					},
				},

				// === Decision Table Operations ===
				{
					Name:        "configure_decision_table",
					Description: "Configure the structure of a decisionTableNode by setting input columns, output columns, and hit policy. Use this when creating a new decision table or restructuring an existing one. After configuration, use add_decision_table_rule to populate rows.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the decision table node to configure",
							},
							"inputs": {
								Type:        genai.TypeArray,
								Description: "Array of input column definitions",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"name": {
											Type:        genai.TypeString,
											Description: "Display name for the input column",
										},
										"field": {
											Type:        genai.TypeString,
											Description: "Variable field name (e.g., academic_year, subject_level)",
										},
									},
								},
							},
							"outputs": {
								Type:        genai.TypeArray,
								Description: "Array of output column definitions",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"name": {
											Type:        genai.TypeString,
											Description: "Display name for the output column",
										},
										"field": {
											Type:        genai.TypeString,
											Description: "Variable field name (e.g., output, result)",
										},
									},
								},
							},
							"hitPolicy": {
								Type:        genai.TypeString,
								Description: "How multiple matching rules are handled: 'first' (stop at first match), 'collect' (gather all matches)",
								Enum:        []string{"first", "collect"},
							},
						},
						Required: []string{"nodeName", "inputs", "outputs"},
					},
				},
				{
					Name:        "update_decision_table_rule",
					Description: `Modify specific columns of an existing rule in a decisionTableNode. ruleId can be a row number (1-based) or UUID. updatesJson is a JSON string mapping field names to new values. Include ALL columns you want to change. Example: update_decision_table_rule("Year Check", "1", "{\"academic_year\": \"1\", \"subject_level\": \"1,2,3\", \"output\": \"true\"}")`,
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the decision table node",
							},
							"ruleId": {
								Type:        genai.TypeString,
								Description: "Row number (1-based, e.g. '1' for first rule) or UUID of the rule to update.",
							},
							"updatesJson": {
								Type:        genai.TypeString,
								Description: `A JSON string with field_name:value pairs for columns to update. Example: {"academic_year": "1", "subject_level": "1,2,3", "output": "true"}`,
							},
						},
						Required: []string{"nodeName", "ruleId", "updatesJson"},
					},
				},
				{
					Name:        "add_decision_table_rule",
					Description: `Append a new rule row to a decisionTableNode. ruleJson is a JSON string with field_name:value pairs for ALL input and output columns. Use field names from the table schema. Example: add_decision_table_rule("Year Check", "{\"academic_year\": \"1\", \"subject_level\": \"1\", \"output\": \"true\"}")`,
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the decision table node",
							},
							"ruleJson": {
								Type:        genai.TypeString,
								Description: `A JSON string with field_name:value pairs for all columns. Example: {"academic_year": "1", "subject_level": "1", "output": "true"}`,
							},
						},
						Required: []string{"nodeName", "ruleJson"},
					},
				},
				{
					Name:        "delete_decision_table_rule",
					Description: "Remove a specific rule row from a decisionTableNode by its ruleId. The rule is permanently deleted. Use when user wants to remove a condition from the table. ruleId can be either the UUID of the rule OR a row number (1-based, e.g., '1' for first rule).",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the decision table node",
							},
							"ruleId": {
								Type:        genai.TypeString,
								Description: "ID of the rule to delete. Can be UUID (e.g., 'abc-123-def') or row number (e.g., '1' for first rule, '2' for second).",
							},
						},
						Required: []string{"nodeName", "ruleId"},
					},
				},

				// === Switch Node Operations ===
				{
					Name:        "add_switch_case",
					Description: "Add a conditional case branch to a switchNode. Provide a condition expression (e.g. 'credits >= 15') or set isDefault=true for the fallback path. After adding, use add_edge with sourceHandle to connect the case to a target node.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the switch node",
							},
							"condition": {
								Type:        genai.TypeString,
								Description: "Condition expression (e.g., 'credits >= 15')",
							},
							"isDefault": {
								Type:        genai.TypeBoolean,
								Description: "Whether this is the default case",
							},
						},
						Required: []string{"nodeName"},
					},
				},
				{
					Name:        "update_switch_case",
					Description: "Change the condition expression of an existing case in a switchNode. The caseId must match an existing case statement. Does not affect edges connected to this case.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the switch node",
							},
							"caseId": {
								Type:        genai.TypeString,
								Description: "ID of the case to update",
							},
							"condition": {
								Type:        genai.TypeString,
								Description: "New condition expression",
							},
						},
						Required: []string{"nodeName", "caseId", "condition"},
					},
				},
				{
					Name:        "remove_switch_case",
					Description: "Remove a case branch from a switchNode. PREREQUISITE: delete any edges connected to this case's sourceHandle first. Fails if edges reference this case.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the switch node",
							},
							"caseId": {
								Type:        genai.TypeString,
								Description: "ID of the case to remove",
							},
						},
						Required: []string{"nodeName", "caseId"},
					},
				},

				// === Expression Node Operations ===
				{
					Name:        "update_expression",
					Description: "Replace all expressions in an expressionNode. Each expression maps a key (variable name) to a value (formula). Replaces the entire expression list — include all expressions, not just changed ones.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"nodeName": {
								Type:        genai.TypeString,
								Description: "Name of the expression node",
							},
							"expressions": {
								Type:        genai.TypeArray,
								Description: "Array of expression objects",
								Items: &genai.Schema{
									Type: genai.TypeObject,
									Properties: map[string]*genai.Schema{
										"key": {
											Type:        genai.TypeString,
											Description: "Variable name to assign result",
										},
										"value": {
											Type:        genai.TypeString,
											Description: "Expression to evaluate",
										},
									},
								},
							},
						},
						Required: []string{"nodeName", "expressions"},
					},
				},

				// === Meta Operations ===
				{
					Name:        "ask_user",
					Description: "Request clarification when user intent is ambiguous. ALWAYS use this when uncertain.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"question": {
								Type:        genai.TypeString,
								Description: "Clear question to ask the user",
							},
							"options": {
								Type:        genai.TypeArray,
								Description: "Suggested options for user to choose from",
								Items:       &genai.Schema{Type: genai.TypeString},
							},
							"context": {
								Type:        genai.TypeString,
								Description: "Why clarification is needed",
							},
						},
						Required: []string{"question"},
					},
				},
				{
					Name:        "validate_graph",
					Description: "Run comprehensive validation: checks for cycles, dangling edges, orphaned nodes, unreachable nodes, and required input/output nodes. Use BEFORE complex multi-step changes to verify current state. Returns validation report with errors.",
					Parameters: &genai.Schema{
						Type:       genai.TypeObject,
						Properties: map[string]*genai.Schema{},
					},
				},
				{
					Name:        "REFUSE",
					Description: "Reject the user's request and explain why. Use when: value violates Input Schema, operation would create invalid state, request is impossible given current graph structure. Always provide a clear reason and optionally suggest how user can rephrase.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"reason": {
								Type:        genai.TypeString,
								Description: "Clear explanation of why request is rejected",
							},
							"suggestion": {
								Type:        genai.TypeString,
								Description: "Optional: how user could rephrase request",
							},
						},
						Required: []string{"reason"},
					},
				},
			},
		},
	}
}

// ActionResponse represents the structured response from AI
type ActionResponse struct {
	Action     string                 `json:"action"`
	Parameters map[string]interface{} `json:"parameters"`
	Reasoning  string                 `json:"reasoning,omitempty"`
}

// ValidationResult contains graph validation output
type ValidationResult struct {
	IsValid      bool     `json:"is_valid"`
	Errors       []string `json:"errors,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
	CycleDetected bool    `json:"cycle_detected"`
	OrphanedNodes []string `json:"orphaned_nodes,omitempty"`
}
