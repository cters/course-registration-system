package enrollment

import "fmt"

type PrerequisiteRule struct{}

func NewPrerequisiteRule() *PrerequisiteRule {
	return &PrerequisiteRule{}
}

func (r *PrerequisiteRule) Evaluate(snap *EnrollmentSnapshot) HardRuleResult {
	// Check required prerequisites (must have completed before)
	if snap.RequiresMask != 0 {
		if (snap.StudentPassedMask & snap.RequiresMask) != snap.RequiresMask {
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