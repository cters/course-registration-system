package evaluators

import (
	"fmt"
	"strconv"
	"strings"
)

// EvaluateExpression evaluates a simple arithmetic expression against a context
// Currently supports only addition and subtraction (MVP scope)
// Format: "<field> <operator> <number>"
// Examples: "credits + 10", "balance - 5"
func EvaluateExpression(expr string, ctx map[string]interface{}) (interface{}, error) {
	// NOTE:
	// expressionNode currently supports only simple arithmetic expressions:
	// "<field> + <number>" or "<field> - <number>"
	// This is intentional for MVP.
	parts := strings.Fields(expr)
	if len(parts) != 3 {
		return nil, fmt.Errorf("unsupported expression format: %s", expr)
	}
	
	field := parts[0]
	operator := parts[1]
	operandStr := parts[2]

	left, ok := ctx[field]
	if !ok {
		return nil, fmt.Errorf("field %s not found in context", field)
	}

	leftNum, ok := left.(float64)
	if !ok {
		return nil, fmt.Errorf("field %s is not a number", field)
	}

	rightNum, err := strconv.ParseFloat(operandStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid operand %s", operandStr)
	}

	switch operator {
	case "+":
		return leftNum + rightNum, nil
	case "-":
		return leftNum - rightNum, nil
	default:
		return nil, fmt.Errorf("unsupported operator %s", operator)
	}
}
