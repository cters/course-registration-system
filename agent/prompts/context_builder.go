package prompts

import (
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// ContextBuilder assembles prompts from graph state.
// It is deliberately unaware of HTTP, databases, or any backend concerns —
// schema information is passed by the caller rather than queried internally.
type ContextBuilder struct{}

func NewContextBuilder() *ContextBuilder {
	return &ContextBuilder{}
}

// BuildModifyGraphPrompt constructs the full prompt for a graph modification request.
// inputSchema is the decision's input schema string, passed by the backend caller.
// Pass an empty string if the schema is unavailable.
func (b *ContextBuilder) BuildModifyGraphPrompt(
	graph *aggregates.DecisionGraph,
	inputSchema string,
	userRequest string,
) string {
	context := b.buildSanitizedContext(graph, inputSchema)
	return fmt.Sprintf(`%s
%s

Please analyze this request and execute the necessary actions to modify the graph.`, context, userRequest)
}

// BuildGraphContext returns just the sanitized graph context (without user request).
// Useful for multi-turn conversation history.
func (b *ContextBuilder) BuildGraphContext(
	graph *aggregates.DecisionGraph,
	inputSchema string,
) string {
	return b.buildSanitizedContext(graph, inputSchema)
}

// buildSanitizedContext formats graph state into a compact, token-efficient string.
func (b *ContextBuilder) buildSanitizedContext(graph *aggregates.DecisionGraph, inputSchema string) string {
	sanitized := map[string]interface{}{
		"nodes": b.sanitizeNodes(graph.Nodes),
		"edges": b.sanitizeEdges(graph.Edges),
	}

	jsonBytes, err := json.Marshal(sanitized)
	if err != nil {
		jsonBytes = []byte("{}")
	}

	schema := inputSchema
	if schema == "" {
		schema = "N/A"
	}

	return fmt.Sprintf("GRAPH:%s\nSCHEMA:%s\nREQUEST:", string(jsonBytes), schema)
}

func (b *ContextBuilder) sanitizeNodes(nodes map[string]*entities.Node) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(nodes))
	for _, node := range nodes {
		n := map[string]interface{}{
			"id":   node.ID,
			"name": node.Name,
			"type": node.Type,
		}
		if len(node.Content) > 0 {
			switch node.Type {
			case entities.DecisionTableNode:
				var contentMap map[string]interface{}
				if json.Unmarshal(node.Content, &contentMap) == nil {
					n["content"] = b.sanitizeDecisionTableContent(contentMap)
				}
			case entities.FunctionNode:
				// Show a short preview of the JS code, not the full text
				var code string
				if json.Unmarshal(node.Content, &code) == nil && code != "" {
					preview := code
					if len(preview) > 80 {
						preview = preview[:80] + "…"
					}
					n["content"] = map[string]interface{}{"codePreview": preview}
				}
			default:
				var contentMap map[string]interface{}
				if json.Unmarshal(node.Content, &contentMap) == nil {
					filtered := make(map[string]interface{}, len(contentMap))
					for k, v := range contentMap {
						if s, ok := v.(string); ok && s == "" {
							continue
						}
						filtered[k] = v
					}
					if len(filtered) > 0 {
						n["content"] = filtered
					}
				}
			}
		}
		result = append(result, n)
	}
	return result
}

// sanitizeDecisionTableContent strips full rule lists to save tokens,
// keeping only schema columns and a small number of rule summaries.
func (b *ContextBuilder) sanitizeDecisionTableContent(contentMap map[string]interface{}) map[string]interface{} {
	content := make(map[string]interface{})

	if inputs, ok := contentMap["inputs"]; ok {
		content["inputs"] = inputs
	}
	if outputs, ok := contentMap["outputs"]; ok {
		content["outputs"] = outputs
	}
	if hitPolicy, ok := contentMap["hitPolicy"]; ok {
		content["hitPolicy"] = hitPolicy
	}

	if rules, ok := contentMap["rules"].([]interface{}); ok {
		content["ruleCount"] = len(rules)

		fieldNames := b.buildFieldNameMap(content)

		maxRules := 3
		if len(rules) < maxRules {
			maxRules = len(rules)
		}
		summaries := make([]map[string]interface{}, 0, maxRules)
		for i := 0; i < maxRules; i++ {
			summary := make(map[string]interface{})
			summary["rowNumber"] = i + 1

			switch ruleMap := rules[i].(type) {
			case map[string]string:
				for columnID, value := range ruleMap {
					if columnID == "_id" {
						continue
					}
					if fieldName, exists := fieldNames[columnID]; exists {
						summary[fieldName] = value
					} else {
						summary[columnID] = value
					}
				}
			case map[string]interface{}:
				for columnID, value := range ruleMap {
					if columnID == "_id" {
						continue
					}
					if fieldName, exists := fieldNames[columnID]; exists {
						summary[fieldName] = fmt.Sprintf("%v", value)
					} else {
						summary[columnID] = fmt.Sprintf("%v", value)
					}
				}
			}
			summaries = append(summaries, summary)
		}
		content["ruleSummaries"] = summaries
	}

	return content
}

func (b *ContextBuilder) buildFieldNameMap(content map[string]interface{}) map[string]string {
	fieldNames := make(map[string]string)

	if inputArr, ok := content["inputs"].([]interface{}); ok {
		for _, inp := range inputArr {
			if inpMap, ok := inp.(map[string]interface{}); ok {
				if id, ok := inpMap["id"].(string); ok {
					if field, ok := inpMap["field"].(string); ok {
						fieldNames[id] = field
					}
				}
			}
		}
	}

	if outArr, ok := content["outputs"].([]interface{}); ok {
		for _, out := range outArr {
			if outMap, ok := out.(map[string]interface{}); ok {
				if id, ok := outMap["id"].(string); ok {
					if field, ok := outMap["field"].(string); ok {
						fieldNames[id] = field
					}
				}
			}
		}
	}

	return fieldNames
}

func (b *ContextBuilder) sanitizeEdges(edges []entities.Edge) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(edges))
	for _, edge := range edges {
		e := map[string]interface{}{
			"id":       edge.ID,
			"sourceId": edge.SourceID,
			"targetId": edge.TargetID,
		}
		if edge.SourceHandle != nil {
			e["sourceHandle"] = *edge.SourceHandle
		}
		result = append(result, e)
	}
	return result
}
