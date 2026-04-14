package tools

import (
	"context"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// ConfigureDecisionTable sets up the inputs, outputs, and hit policy for a decision table node.
func ConfigureDecisionTable(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName := params["nodeName"].(string)

	node, err := findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	if node.Content == nil {
		node.Content = make(map[string]interface{})
	}

	if inputsRaw, ok := params["inputs"]; ok {
		inputsArray := inputsRaw.([]interface{})
		inputs := make([]map[string]interface{}, len(inputsArray))
		for i, item := range inputsArray {
			inputMap := item.(map[string]interface{})
			inputs[i] = map[string]interface{}{
				"id":    uuid.New().String(),
				"name":  inputMap["name"].(string),
				"field": inputMap["field"].(string),
			}
		}
		node.Content["inputs"] = inputs
	}

	if outputsRaw, ok := params["outputs"]; ok {
		outputsArray := outputsRaw.([]interface{})
		outputs := make([]map[string]interface{}, len(outputsArray))
		for i, item := range outputsArray {
			outputMap := item.(map[string]interface{})
			outputs[i] = map[string]interface{}{
				"id":    uuid.New().String(),
				"name":  outputMap["name"].(string),
				"field": outputMap["field"].(string),
			}
		}
		node.Content["outputs"] = outputs
	}

	hitPolicy := "first"
	if hp, ok := params["hitPolicy"]; ok {
		hitPolicy = hp.(string)
	}
	node.Content["hitPolicy"] = hitPolicy

	if _, hasRules := node.Content["rules"]; !hasRules {
		node.Content["rules"] = []interface{}{}
	}

	node.Content["inputField"] = nil
	node.Content["outputPath"] = nil
	node.Content["passThrough"] = true
	node.Content["executionMode"] = "single"

	return graph, nil
}
