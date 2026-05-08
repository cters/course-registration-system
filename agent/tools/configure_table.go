package tools

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

// ConfigureDecisionTable sets up the inputs, outputs, and hit policy for a decision table node.
// Existing rules are preserved when only columns/hitPolicy are reconfigured.
func ConfigureDecisionTable(ctx context.Context, graph *aggregates.DecisionGraph, params map[string]interface{}) (*aggregates.DecisionGraph, error) {
	nodeName, ok := params["nodeName"].(string)
	if !ok || nodeName == "" {
		return graph, fmt.Errorf("nodeName is required")
	}

	node, err := findNodeByNameAndType(graph, nodeName, entities.DecisionTableNode)
	if err != nil {
		return graph, err
	}

	// Preserve existing config; default to empty if none.
	config, err := parseTableConfig(node)
	if err != nil {
		config = &entities.TableConfig{}
	}

	if inputsRaw, ok := params["inputs"]; ok {
		inputsArray, ok := inputsRaw.([]interface{})
		if !ok {
			return graph, fmt.Errorf("inputs must be an array")
		}
		inputs := make([]entities.TableInput, 0, len(inputsArray))
		for _, item := range inputsArray {
			m, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			inputs = append(inputs, entities.TableInput{
				ID:    uuid.New().String(),
				Name:  fmt.Sprintf("%v", m["name"]),
				Field: fmt.Sprintf("%v", m["field"]),
			})
		}
		config.Inputs = inputs
	}

	if outputsRaw, ok := params["outputs"]; ok {
		outputsArray, ok := outputsRaw.([]interface{})
		if !ok {
			return graph, fmt.Errorf("outputs must be an array")
		}
		outputs := make([]entities.TableOutput, 0, len(outputsArray))
		for _, item := range outputsArray {
			m, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			outputs = append(outputs, entities.TableOutput{
				ID:    uuid.New().String(),
				Name:  fmt.Sprintf("%v", m["name"]),
				Field: fmt.Sprintf("%v", m["field"]),
			})
		}
		config.Outputs = outputs
	}

	if hp, ok := params["hitPolicy"].(string); ok && hp != "" {
		config.HitPolicy = hp
	} else if config.HitPolicy == "" {
		config.HitPolicy = "first"
	}

	if config.Rules == nil {
		config.Rules = []map[string]string{}
	}

	return graph, writeContentBack(node, config)
}
