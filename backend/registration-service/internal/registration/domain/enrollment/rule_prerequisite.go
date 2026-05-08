package enrollment

import "fmt"

type PrerequisiteRule struct{}

func NewPrerequisiteRule() *PrerequisiteRule {
	return &PrerequisiteRule{}
}

// maskIsZero returns true if all words are zero (empty mask).
func maskIsZero(m []uint64) bool {
	for _, w := range m {
		if w != 0 {
			return false
		}
	}
	return true
}

// maskHasAll checks if (m & required) == required.
func maskHasAll(m, required []uint64) bool {
	for i := range required {
		var mv uint64
		if i < len(m) {
			mv = m[i]
		}
		if (mv & required[i]) != required[i] {
			return false
		}
	}
	return true
}

// maskOr returns (a | b).
func maskOr(a, b []uint64) []uint64 {
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	result := make([]uint64, maxLen)
	for i := 0; i < maxLen; i++ {
		var av, bv uint64
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		result[i] = av | bv
	}
	return result
}

// maskAndNot returns (a &^ b) — bits in a NOT in b.
func maskAndNot(a, b []uint64) []uint64 {
	result := make([]uint64, len(a))
	for i := range a {
		var bv uint64
		if i < len(b) {
			bv = b[i]
		}
		result[i] = a[i] &^ bv
	}
	return result
}

func (r *PrerequisiteRule) Evaluate(snap *EnrollmentSnapshot) HardRuleResult {
	// Check required prerequisites (must have completed before)
	if !maskIsZero(snap.RequiresMask) {
		if !maskHasAll(snap.StudentPassedMask, snap.RequiresMask) {
			missingMask := maskAndNot(snap.RequiresMask, snap.StudentPassedMask)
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
	if !maskIsZero(snap.ParallelMask) {
		combinedMask := maskOr(snap.StudentPassedMask, snap.RegisteringSubjectsMask)
		if !maskHasAll(combinedMask, snap.ParallelMask) {
			missingMask := maskAndNot(snap.ParallelMask, combinedMask)
			return NewHardRuleResultFail(HardRuleViolation{
				Rule:    HardRulePrerequisite,
				Message: fmt.Sprintf("Missing parallel prerequisites for subject %s", snap.CourseID),
				Details: map[string]any{
					"subject_id":          snap.CourseID,
					"parallel_mask":       snap.ParallelMask,
					"student_passed_mask": snap.StudentPassedMask,
					"registering_mask":    snap.RegisteringSubjectsMask,
					"combined_mask":       combinedMask,
					"missing_mask":        missingMask,
					"type":                "parallel",
				},
			})
		}
	}

	return NewHardRuleResultPass()
}