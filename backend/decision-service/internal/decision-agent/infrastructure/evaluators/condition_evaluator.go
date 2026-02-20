package evaluators

import (
	"fmt"
	"strconv"
	"strings"
)

// EvaluateCondition evaluates a simple condition expression against a context
// Supports operators: >, <, >=, <=, ==, !=
// Format: "<field> <operator> <value>"
// Examples: "credits > 10", "status == active"
func EvaluateCondition(ctx map[string]interface{}, condition string) (bool, error) {
	parts := strings.Fields(condition)
	if len(parts) != 3 {
		return false, fmt.Errorf("unsupported condition format: %s", condition)
	}

	key := parts[0]
	operator := parts[1]
	valStr := parts[2]

	actualVal, exists := ctx[key]
	if !exists {
		return false, fmt.Errorf("variable '%s' not found in context", key)
	}

	actualFloat, ok := actualVal.(float64)
	if !ok {
		// If not a number, try basic string comparison
		if operator == "==" {
			return fmt.Sprintf("%v", actualVal) == valStr, nil
		}
		return false, fmt.Errorf("field '%s' is not a number", key)
	}

	targetFloat, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return false, fmt.Errorf("invalid number in condition: %s", valStr)
	}

	// Perform comparison
	switch operator {
	case ">":
		return actualFloat > targetFloat, nil
	case "<":
		return actualFloat < targetFloat, nil
	case ">=":
		return actualFloat >= targetFloat, nil
	case "<=":
		return actualFloat <= targetFloat, nil
	case "==":
		return actualFloat == targetFloat, nil
	case "!=":
		return actualFloat != targetFloat, nil
	default:
		return false, fmt.Errorf("unsupported operator: %s", operator)
	}
}
