package prompts

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
	decision_domain "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

type ContextBuilder struct{
	decisionRepo decision_domain.DecisionRepository
}

func NewContextBuilder(decisionRepo decision_domain.DecisionRepository) *ContextBuilder {
    return &ContextBuilder{
		decisionRepo: decisionRepo,
	}
}

func (b *ContextBuilder) BuildSanitizedContext(graph *aggregates.DecisionGraph, decisionID string) (string, error) {
    sanitized := map[string]interface{}{
        "nodes": b.sanitizeNodes(graph.Nodes),
        "edges": b.sanitizeEdges(graph.Edges),
    }
    
    // Use compact JSON (no indentation) to minimize token usage
    jsonBytes, err := json.Marshal(sanitized)
    if err != nil {
        return "", err
    }
    
    return fmt.Sprintf("GRAPH:%s\nSCHEMA:%s\nREQUEST:", string(jsonBytes), b.getInputSchema(decisionID)), nil
}

func (b *ContextBuilder) sanitizeNodes(nodes map[string]*entities.Node) []map[string]interface{} {
    result := make([]map[string]interface{}, 0, len(nodes))
    for _, node := range nodes {
        n := map[string]interface{}{
            "id":   node.ID,
            "name": node.Name,
            "type": node.Type,
        }
        // Only include content for nodes that have configurable data (saves tokens)
        if node.Content != nil {
            // For decision tables, strip out rules to save tokens - keep only structure
            if node.Type == "decisionTableNode" {
                content := make(map[string]interface{})
                contentMap := node.Content
                
                // Include inputs with field names for AI to match user intent
                if inputs, ok := contentMap["inputs"]; ok {
                    content["inputs"] = inputs
                }
                // Include outputs with field names
                if outputs, ok := contentMap["outputs"]; ok {
                    content["outputs"] = outputs
                }
                if hitPolicy, ok := contentMap["hitPolicy"]; ok {
                    content["hitPolicy"] = hitPolicy
                }
                
                // Include rule summaries (first 5 rules) to help AI understand current state
                if rules, ok := contentMap["rules"].([]interface{}); ok {
                    content["ruleCount"] = len(rules)
                    
                    // Build field mapping for readable summaries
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
                    
                    // Create readable summaries for first 3 rules (reduced to save tokens)
                    maxRules := 3
                    if len(rules) < maxRules {
                        maxRules = len(rules)
                    }
                    summaries := make([]map[string]interface{}, 0, maxRules)
                    for i := 0; i < maxRules; i++ {
                        summary := make(map[string]interface{})
                        summary["rowNumber"] = i + 1  // 1-based for user reference
                        
                        // Handle both map[string]string and map[string]interface{}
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
                        default:
                            continue
                        }
                        summaries = append(summaries, summary)
                    }
                    content["ruleSummaries"] = summaries
                }
                
                n["content"] = content
            } else {
                n["content"] = node.Content
            }
        }
        result = append(result, n)
    }
    return result
}

func (b *ContextBuilder) sanitizeEdges(edges []entities.Edge) []map[string]interface{} {
    result := []map[string]interface{}{}
    for _, edge := range edges {
		e := map[string]interface{}{
			"id": edge.ID,
			"sourceId": edge.SourceID,
			"targetId": edge.TargetID,
		}
		if edge.SourceHandle != nil {
			e["sourceHandle"] = *(edge.SourceHandle)
		}
		result = append(result, e)
    }
    return result
}

func (b *ContextBuilder) getInputSchema(decisionID string) string {
	decisionIDInt, err := strconv.Atoi(decisionID)
	if err != nil {
		return "N/A"
	}
	decision, err := b.decisionRepo.FindByID(context.Background(), decisionIDInt)
	if err != nil || decision == nil {
		return "N/A"
	}
    return string(decision.InputSchema()) 
}

func (b *ContextBuilder) BuildModifyGraphPrompt(graph *aggregates.DecisionGraph, userRequest string) string {
	sanitized, _ := b.BuildSanitizedContext(graph, "")
	return fmt.Sprintf(`%s
%s

Please analyze this request and execute the necessary actions to modify the graph.`, sanitized, userRequest)
}

func (b *ContextBuilder) BuildGraphContext(graph *aggregates.DecisionGraph) string {
	sanitized, _ := b.BuildSanitizedContext(graph, "")
	return sanitized
}