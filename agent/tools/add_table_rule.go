package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// AddDecisionTableRule appends a new rule row to a decision table node.
func AddDecisionTableRule(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	ruleJson, ok := params["ruleJson"].(string)
	if !ok {
		return graph, fmt.Errorf("ruleJson must be a JSON string")
	}
	var ruleData map[string]interface{}
	if err := json.Unmarshal([]byte(ruleJson), &ruleData); err != nil {
		return graph, fmt.Errorf("invalid rule JSON: %w", err)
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

	newRule := map[string]string{"_id": uuid.New().String()}
	for fieldName, value := range ruleData {
		columnID, exists := fieldToID[fieldName]
		if !exists {
			columnID = fieldName
		}
		newRule[columnID] = fmt.Sprintf("%v", value)
	}

	if len(newRule) == 1 {
		return graph, fmt.Errorf("empty rule data received — AI sent rule with no column values. ruleData: %+v, fieldToID: %+v", ruleData, fieldToID)
	}

	config.Rules = append(config.Rules, newRule)
	return graph, writeContentBack(node, config)
}
