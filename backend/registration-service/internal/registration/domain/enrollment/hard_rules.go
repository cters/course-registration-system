package enrollment

import (
	"fmt"
)

type HardRuleType string

const (
	HardRulePrerequisite     HardRuleType = "PREREQUISITE"
	HardRuleScheduleConflict HardRuleType = "SCHEDULE_CONFLICT"
)

// HardRuleViolation represents a single hard rule failure
type HardRuleViolation struct {
	Rule    HardRuleType
	Message string
	Details map[string]any
}

func (v HardRuleViolation) Error() string {
	return fmt.Sprintf("%s: %s", v.Rule, v.Message)
}

type HardRuleResult struct {
	Passed     bool
	Violations []HardRuleViolation
}

func NewHardRuleResultPass() HardRuleResult {
	return HardRuleResult{Passed: true}
}

func NewHardRuleResultFail(violations ...HardRuleViolation) HardRuleResult {
	return HardRuleResult{
		Passed:     false,
		Violations: violations,
	}
}

func (r HardRuleResult) FirstViolation() *HardRuleViolation {
	if len(r.Violations) > 0 {
		return &r.Violations[0]
	}
	return nil
}
