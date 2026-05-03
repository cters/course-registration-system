package tools

import (
	"context"
	"fmt"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// DeleteDecisionTableRule removes a specific rule row from a decision table.
func DeleteDecisionTableRule(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)
	ruleID := params["ruleId"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	config, err := parseTableConfig(node)
	if err != nil {
		return graph, err
	}

	var targetRuleID string
	if rowIndex, err := strconv.Atoi(ruleID); err == nil && rowIndex > 0 && rowIndex <= len(config.Rules) {
		targetRuleID = config.Rules[rowIndex-1]["_id"]
	} else {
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
