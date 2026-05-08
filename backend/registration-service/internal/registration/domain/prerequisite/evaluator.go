package prerequisite

// ============================================================================
// Prerequisite Result Evaluator - Policy Decision Function
// ============================================================================
//
// SEPARATION OF CONCERNS:
// - CheckSubjectPrerequisites() produces FACTS about what's missing
// - EvaluatePrerequisiteResult() applies POLICY to decide if registration is allowed
//
// This separation allows:
// - Different policies for different scenarios (normal, late registration, override)
// - Easy auditing of what facts led to what decision
// - Future: Policy could be externalized to a Decision Engine

// EvaluatePrerequisiteResult interprets a PrerequisiteCheckResult and makes a registration decision.
//
// Decision Logic:
// 1. If ANY required prerequisite is missing → FAIL
// 2. If ANY parallel prerequisite is missing → FAIL
// 3. If ANY recommended prerequisite is missing → PASS_WITH_WARNING
// 4. If ALL prerequisites are met → PASS
//
// This is a PURE FUNCTION - no I/O, deterministic output.
func EvaluatePrerequisiteResult(result PrerequisiteCheckResult) RegistrationDecision {
	// Priority 1: Required prerequisites block registration
	if len(result.MissingRequired) > 0 {
		return DecisionFail
	}

	// Priority 2: Parallel prerequisites block registration
	if len(result.MissingParallel) > 0 {
		return DecisionFail
	}

	// Priority 3: Recommended prerequisites generate warnings only
	if len(result.MissingRecommended) > 0 {
		return DecisionPassWithWarning
	}

	// All prerequisites satisfied
	return DecisionPass
}

// ============================================================================
// Detailed Evaluation with Explanations
// ============================================================================

// EvaluationExplanation provides detailed reasoning for a decision.
type EvaluationExplanation struct {
	Decision         RegistrationDecision
	Reasons          []string
	Warnings         []string
	SuggestedActions []string
}

// SubjectCodeLookup is a function type for resolving subject index to code
type SubjectCodeLookup func(SubjectIndex) string

// EvaluateResultWithExplanation returns a detailed evaluation with human-readable explanations.
// This is useful for:
// - Debugging
// - Audit trails
// - User-facing error messages
func EvaluateResultWithExplanation(
	result PrerequisiteCheckResult,
	subjectLookup SubjectCodeLookup,
) EvaluationExplanation {
	explanation := EvaluationExplanation{
		Decision:         DecisionPass,
		Reasons:          make([]string, 0),
		Warnings:         make([]string, 0),
		SuggestedActions: make([]string, 0),
	}

	// Check required prerequisites
	for _, missing := range result.MissingRequired {
		subjectCode := subjectLookup(missing.SubjectIndex)
		explanation.Decision = DecisionFail

		if missing.ActualGrade == GradeNotTaken {
			explanation.Reasons = append(explanation.Reasons,
				"Thiếu môn tiên quyết: "+subjectCode+" (chưa học)")
			explanation.SuggestedActions = append(explanation.SuggestedActions,
				"Đăng ký và hoàn thành môn "+subjectCode+" trước")
		} else {
			explanation.Reasons = append(explanation.Reasons,
				"Điểm môn tiên quyết "+subjectCode+" không đạt yêu cầu"+
					" (cần: "+missing.RequiredGrade.String()+", hiện tại: "+missing.ActualGrade.String()+")")
			explanation.SuggestedActions = append(explanation.SuggestedActions,
				"Học lại môn "+subjectCode+" để đạt điểm tối thiểu "+missing.RequiredGrade.String())
		}
	}

	// Check parallel prerequisites (only if not already failed)
	for _, missing := range result.MissingParallel {
		subjectCode := subjectLookup(missing.SubjectIndex)

		if explanation.Decision == DecisionPass {
			explanation.Decision = DecisionFail
		}

		explanation.Reasons = append(explanation.Reasons,
			"Thiếu môn song hành: "+subjectCode+" (chưa hoàn thành và không đăng ký cùng lúc)")
		explanation.SuggestedActions = append(explanation.SuggestedActions,
			"Đăng ký môn "+subjectCode+" cùng học kỳ này hoặc hoàn thành trước")
	}

	// Check recommended prerequisites (warnings only)
	for _, missing := range result.MissingRecommended {
		subjectCode := subjectLookup(missing.SubjectIndex)

		if explanation.Decision == DecisionPass {
			explanation.Decision = DecisionPassWithWarning
		}

		explanation.Warnings = append(explanation.Warnings,
			"Khuyến nghị hoàn thành môn "+subjectCode+" trước để hiểu bài tốt hơn")
	}

	return explanation
}

// ============================================================================
// Quick Decision Functions
// ============================================================================

// IsAllowed returns true if registration is allowed (with or without warnings).
func IsAllowed(decision RegistrationDecision) bool {
	return decision == DecisionPass || decision == DecisionPassWithWarning
}

// IsFailed returns true if registration is blocked.
func IsFailed(decision RegistrationDecision) bool {
	return decision == DecisionFail
}

// HasWarnings returns true if there are warnings but registration is allowed.
func HasWarnings(decision RegistrationDecision) bool {
	return decision == DecisionPassWithWarning
}

// ============================================================================
// Combined Check and Evaluate
// ============================================================================

// CheckAndEvaluate performs prerequisite checking and evaluation in one call.
// This is a convenience function for simple use cases.
func CheckAndEvaluate(
	targetSubjectID SubjectID,
	targetSemester SemesterID,
	completedSubjects Bitmask64,
	registeringSubjects Bitmask64,
	prereqSpec SubjectPrerequisiteSpec,
) (PrerequisiteCheckResult, RegistrationDecision) {
	result := CheckSubjectPrerequisites(
		targetSubjectID,
		targetSemester,
		completedSubjects,
		registeringSubjects,
		prereqSpec,
	)
	decision := EvaluatePrerequisiteResult(result)
	return result, decision
}
