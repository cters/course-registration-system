package enrollment

import (
	"fmt"
)

// ============================================================================
// HARD RULES - System Invariants (Code-level, Non-overridable)
// ============================================================================
// Hard rules are deterministic invariants that MUST be enforced in code.
// They are evaluated FIRST and cannot be bypassed by soft rules (JDM).
//
// Hard rules are:
// 1. Fast and allocation-light
// 2. Pure functions (no I/O)
// 3. Deterministic

// HardRuleType identifies the type of hard rule
type HardRuleType string

const (
	HardRulePrerequisite     HardRuleType = "PREREQUISITE"
	HardRuleScheduleConflict HardRuleType = "SCHEDULE_CONFLICT"
)

// HardRuleViolation represents a single hard rule failure
type HardRuleViolation struct {
	Rule    HardRuleType      `json:"rule"`
	Message string            `json:"message"`
	Details map[string]any    `json:"details,omitempty"`
}

// Error implements error interface
func (v HardRuleViolation) Error() string {
	return fmt.Sprintf("%s: %s", v.Rule, v.Message)
}

// HardRuleResult contains the outcome of hard rule evaluation
type HardRuleResult struct {
	Passed     bool                `json:"passed"`
	Violations []HardRuleViolation `json:"violations,omitempty"`
}

// NewHardRuleResultPass creates a passing result
func NewHardRuleResultPass() HardRuleResult {
	return HardRuleResult{Passed: true}
}

// NewHardRuleResultFail creates a failing result with violations
func NewHardRuleResultFail(violations ...HardRuleViolation) HardRuleResult {
	return HardRuleResult{
		Passed:     false,
		Violations: violations,
	}
}

// FirstViolation returns the first violation or nil
func (r HardRuleResult) FirstViolation() *HardRuleViolation {
	if len(r.Violations) > 0 {
		return &r.Violations[0]
	}
	return nil
}

// ============================================================================
// HARD RULE: PREREQUISITE CHECK
// ============================================================================
// Uses bitmask-based O(1) checking:
// - Required: (StudentPassedMask & RequiresMask) == RequiresMask
// - Parallel: ((StudentPassedMask | RegisteringMask) & ParallelMask) == ParallelMask

// CheckPrerequisiteHardRule evaluates prerequisite requirements
// This is a HARD RULE - cannot be overridden by JDM
func CheckPrerequisiteHardRule(snap *EnrollmentSnapshot) HardRuleResult {
	// Check required prerequisites (must have completed before)
	if snap.RequiresMask != 0 {
		if (snap.StudentPassedMask & snap.RequiresMask) != snap.RequiresMask {
			// Calculate missing prerequisites
			missingMask := snap.RequiresMask &^ snap.StudentPassedMask
			return NewHardRuleResultFail(HardRuleViolation{
				Rule:    HardRulePrerequisite,
				Message: fmt.Sprintf("Missing required prerequisites for subject %s", snap.CourseID),
				Details: map[string]any{
					"subject_id":          snap.CourseID,
					"requires_mask":       snap.RequiresMask,
					"student_passed_mask": snap.StudentPassedMask,
					"missing_mask":        missingMask,
					"type":                "required",
				},
			})
		}
	}

	// Check parallel prerequisites (completed OR currently registering)
	if snap.ParallelMask != 0 {
		combinedMask := snap.StudentPassedMask | snap.RegisteringSubjectsMask
		if (combinedMask & snap.ParallelMask) != snap.ParallelMask {
			missingMask := snap.ParallelMask &^ combinedMask
			return NewHardRuleResultFail(HardRuleViolation{
				Rule:    HardRulePrerequisite,
				Message: fmt.Sprintf("Missing parallel prerequisites for subject %s", snap.CourseID),
				Details: map[string]any{
					"subject_id":           snap.CourseID,
					"parallel_mask":        snap.ParallelMask,
					"student_passed_mask":  snap.StudentPassedMask,
					"registering_mask":     snap.RegisteringSubjectsMask,
					"combined_mask":        combinedMask,
					"missing_mask":         missingMask,
					"type":                 "parallel",
				},
			})
		}
	}

	return NewHardRuleResultPass()
}

// ============================================================================
// HARD RULE: SCHEDULE CONFLICT CHECK
// ============================================================================
// Uses weeks_mask + time range overlap detection

// ScheduleConflictDetail contains conflict information
type ScheduleConflictDetail struct {
	CandidateClassID int32 `json:"candidate_class_id"`
	ExistingClassID  int32 `json:"existing_class_id"`
	DayOfWeek        int32 `json:"day_of_week"`
	CandidateStart   int32 `json:"candidate_start_period"`
	CandidateEnd     int32 `json:"candidate_end_period"`
	ExistingStart    int32 `json:"existing_start_period"`
	ExistingEnd      int32 `json:"existing_end_period"`
}

// CheckScheduleConflictHardRule evaluates schedule conflicts
// This is a HARD RULE - cannot be overridden by JDM
// Parameters:
//   - hasConflict: result from ConflictService.CheckConflict()
//   - conflictDetail: details if conflict exists
func CheckScheduleConflictHardRule(hasConflict bool, conflictDetail *ScheduleConflictDetail) HardRuleResult {
	if !hasConflict {
		return NewHardRuleResultPass()
	}

	details := map[string]any{
		"has_conflict": true,
	}

	message := "Schedule conflict detected"
	if conflictDetail != nil {
		message = fmt.Sprintf(
			"Class %d conflicts with existing class %d (Day %d, Periods %d-%d vs %d-%d)",
			conflictDetail.CandidateClassID,
			conflictDetail.ExistingClassID,
			conflictDetail.DayOfWeek,
			conflictDetail.CandidateStart,
			conflictDetail.CandidateEnd,
			conflictDetail.ExistingStart,
			conflictDetail.ExistingEnd,
		)
		details["candidate_class_id"] = conflictDetail.CandidateClassID
		details["existing_class_id"] = conflictDetail.ExistingClassID
		details["day_of_week"] = conflictDetail.DayOfWeek
		details["candidate_periods"] = fmt.Sprintf("%d-%d", conflictDetail.CandidateStart, conflictDetail.CandidateEnd)
		details["existing_periods"] = fmt.Sprintf("%d-%d", conflictDetail.ExistingStart, conflictDetail.ExistingEnd)
	}

	return NewHardRuleResultFail(HardRuleViolation{
		Rule:    HardRuleScheduleConflict,
		Message: message,
		Details: details,
	})
}

// ============================================================================
// HARD RULES EVALUATOR
// ============================================================================

// EvaluateHardRules evaluates ALL hard rules and returns on first failure (fail-fast)
// Hard rules are evaluated BEFORE soft rules and cannot be overridden
func EvaluateHardRules(snap *EnrollmentSnapshot, hasScheduleConflict bool, conflictDetail *ScheduleConflictDetail) HardRuleResult {
	// 1. Check prerequisites (O(1) bitmask check)
	if result := CheckPrerequisiteHardRule(snap); !result.Passed {
		return result
	}

	// 2. Check schedule conflicts
	if result := CheckScheduleConflictHardRule(hasScheduleConflict, conflictDetail); !result.Passed {
		return result
	}

	return NewHardRuleResultPass()
}
