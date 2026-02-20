package services

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// handleUpdateTableRule updates a decision table rule
func (e *ActionExecutor) handleUpdateTableRule(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	ruleID := params["ruleId"].(string)

	// Parse updatesJson string to map
	updatesJsonStr, ok := params["updatesJson"].(string)
	if !ok {
		return graph, fmt.Errorf("updatesJson must be a JSON string, got: %T", params["updatesJson"])
	}
	var updates map[string]interface{}
	if err := json.Unmarshal([]byte(updatesJsonStr), &updates); err != nil {
		return graph, fmt.Errorf("invalid updatesJson: %w", err)
	}

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	config, err := parseTableConfig(node)
	if err != nil {
		return graph, err
	}

	// Build field name -> column ID mapping
	fieldToID := make(map[string]string)
	if inputs, ok := node.Content["inputs"].([]interface{}); ok {
		for _, inp := range inputs {
			if inputMap, ok := inp.(map[string]interface{}); ok {
				if field, ok := inputMap["field"].(string); ok {
					if id, ok := inputMap["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}
	if outputs, ok := node.Content["outputs"].([]interface{}); ok {
		for _, out := range outputs {
			if outputMap, ok := out.(map[string]interface{}); ok {
				if field, ok := outputMap["field"].(string); ok {
					if id, ok := outputMap["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}

	// Support both UUID and row index (1-based) for ruleId
	// If ruleID is numeric (e.g., "1", "2"), treat as row index
	var targetRuleID string
	if rowIndex, err := strconv.Atoi(ruleID); err == nil && rowIndex > 0 && rowIndex <= len(config.Rules) {
		// Convert 1-based index to 0-based and get the UUID
		targetRuleID = config.Rules[rowIndex-1]["_id"]
	} else {
		// Use as UUID directly
		targetRuleID = ruleID
	}

	found := false
	for i, rule := range config.Rules {
		if rule["_id"] == targetRuleID {
			// Convert field names to column IDs in updates
			for fieldName, value := range updates {
				columnID, exists := fieldToID[fieldName]
				if !exists {
					columnID = fieldName // Keep as-is if not in schema
				}
				config.Rules[i][columnID] = fmt.Sprintf("%v", value)
			}
			found = true
			break
		}
	}
	if !found {
		return graph, fmt.Errorf("rule not found: %s", ruleID)
	}

	return graph, writeContentBack(node, config)
}

// handleAddTableRule adds a new rule to decision table
func (e *ActionExecutor) handleAddTableRule(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	
	// Parse JSON string to map
	ruleJson := params["ruleJson"].(string)
	var ruleData map[string]interface{}
	if err := json.Unmarshal([]byte(ruleJson), &ruleData); err != nil {
		return graph, fmt.Errorf("invalid rule JSON: %w", err)
	}

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	config, err := parseTableConfig(node)
	if err != nil {
		return graph, err
	}

	// Build field name -> column ID mapping
	fieldToID := make(map[string]string)
	if inputs, ok := node.Content["inputs"].([]interface{}); ok {
		for _, inp := range inputs {
			if inputMap, ok := inp.(map[string]interface{}); ok {
				if field, ok := inputMap["field"].(string); ok {
					if id, ok := inputMap["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}
	if outputs, ok := node.Content["outputs"].([]interface{}); ok {
		for _, out := range outputs {
			if outputMap, ok := out.(map[string]interface{}); ok {
				if field, ok := outputMap["field"].(string); ok {
					if id, ok := outputMap["id"].(string); ok {
						fieldToID[field] = id
					}
				}
			}
		}
	}

	// Convert field names to column IDs
	newRule := map[string]string{"_id": uuid.New().String()}
	for fieldName, value := range ruleData {
		columnID, exists := fieldToID[fieldName]
		if !exists {
			// If field doesn't exist in schema, keep as-is (e.g., _description)
			columnID = fieldName
		}
		newRule[columnID] = fmt.Sprintf("%v", value)
	}
	
	// Debug logging
	if len(newRule) == 1 {
		return graph, fmt.Errorf("empty rule data received - AI sent rule with no column values. ruleData: %+v, fieldToID: %+v", ruleData, fieldToID)
	}
	
	config.Rules = append(config.Rules, newRule)

	return graph, writeContentBack(node, config)
}

// handleDeleteTableRule deletes a rule from decision table
func (e *ActionExecutor) handleDeleteTableRule(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	ruleID := params["ruleId"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	config, err := parseTableConfig(node)
	if err != nil {
		return graph, err
	}

	// Support both UUID and row index (1-based) for ruleId
	var targetRuleID string
	if rowIndex, err := strconv.Atoi(ruleID); err == nil && rowIndex > 0 && rowIndex <= len(config.Rules) {
		// Convert 1-based index to 0-based and get the UUID
		targetRuleID = config.Rules[rowIndex-1]["_id"]
	} else {
		// Use as UUID directly
		targetRuleID = ruleID
	}

	newRules := make([]map[string]string, 0, len(config.Rules))
	found := false
	for _, rule := range config.Rules {
		if rule["_id"] == targetRuleID {
			found = true
			continue
		}
		newRules = append(newRules, rule)
	}
	if !found {
		return graph, fmt.Errorf("rule not found: %s", ruleID)
	}
	config.Rules = newRules

	return graph, writeContentBack(node, config)
}

// handleConfigureDecisionTable configures inputs, outputs, and hit policy for a decision table
func (e *ActionExecutor) handleConfigureDecisionTable(
	graph *aggregates.DecisionGraph,
	params map[string]interface{},
) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := e.findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	// Initialize content map if nil
	if node.Content == nil {
		node.Content = make(map[string]interface{})
	}

	// Parse and set inputs
	if inputsRaw, ok := params["inputs"]; ok {
		inputsArray := inputsRaw.([]interface{})
		inputs := make([]map[string]interface{}, len(inputsArray))
		for i, item := range inputsArray {
			inputMap := item.(map[string]interface{})
			inputID := uuid.New().String()
			inputs[i] = map[string]interface{}{
				"id":    inputID,
				"name":  inputMap["name"].(string),
				"field": inputMap["field"].(string),
			}
		}
		node.Content["inputs"] = inputs
	}

	// Parse and set outputs
	if outputsRaw, ok := params["outputs"]; ok {
		outputsArray := outputsRaw.([]interface{})
		outputs := make([]map[string]interface{}, len(outputsArray))
		for i, item := range outputsArray {
			outputMap := item.(map[string]interface{})
			outputID := uuid.New().String()
			outputs[i] = map[string]interface{}{
				"id":    outputID,
				"name":  outputMap["name"].(string),
				"field": outputMap["field"].(string),
			}
		}
		node.Content["outputs"] = outputs
	}

	// Set hit policy (default to "first")
	hitPolicy := "first"
	if hp, ok := params["hitPolicy"]; ok {
		hitPolicy = hp.(string)
	}
	node.Content["hitPolicy"] = hitPolicy

	// Initialize empty rules array if not exists
	if _, hasRules := node.Content["rules"]; !hasRules {
		node.Content["rules"] = []interface{}{}
	}

	// Set standard decision table properties
	node.Content["inputField"] = nil
	node.Content["outputPath"] = nil
	node.Content["passThrough"] = true
	node.Content["executionMode"] = "single"

	return graph, nil
}
