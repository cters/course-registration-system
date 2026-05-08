package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// UpdateDecisionTableRule modifies specific columns of an existing rule.
func UpdateDecisionTableRule(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	ruleID := params["ruleId"].(string)

	updatesJsonStr, ok := params["updatesJson"].(string)
	if !ok {
		return graph, fmt.Errorf("updatesJson must be a JSON string, got: %T", params["updatesJson"])
	}
	var updates map[string]interface{}
	if err := json.Unmarshal([]byte(updatesJsonStr), &updates); err != nil {
		return graph, fmt.Errorf("invalid updatesJson: %w", err)
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	config, err := parseTableConfig(node)
	if err != nil {
		return graph, err
	}

	fieldToID := buildFieldToIDMap(node)

	var targetRuleID string
	if rowIndex, err := strconv.Atoi(ruleID); err == nil && rowIndex > 0 && rowIndex <= len(config.Rules) {
		targetRuleID = config.Rules[rowIndex-1]["_id"]
	} else {
		targetRuleID = ruleID
	}

	found := false
	for i, rule := range config.Rules {
		if rule["_id"] == targetRuleID {
			for fieldName, value := range updates {
				columnID, exists := fieldToID[fieldName]
				if !exists {
					columnID = fieldName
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
