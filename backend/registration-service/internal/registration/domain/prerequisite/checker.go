package prerequisite

// ============================================================================
// Prerequisite Checker - Pure Function for Subject-Level Evaluation
// ============================================================================
//
// DESIGN PRINCIPLES:
// 1. Pure function - no I/O, no side effects
// 2. All inputs are immutable value types
// 3. Output contains full details for audit trail
// 4. Fail-fast for blocking prerequisites
// 5. Collect all violations for user feedback
//
// REGISTRATION FLOW:
// Student registers CLASS → System checks SUBJECT prerequisites
// This function operates at SUBJECT level only.

// CheckSubjectPrerequisites evaluates if a student meets prerequisites for a subject.
//
// This is a PURE FUNCTION:
// - No I/O operations
// - No database calls
// - No external service calls
// - Deterministic output for same input
//
// BUSINESS RULES (Vietnamese Academic System):
//
// 1. REQUIRED (Tiên quyết):
//    - Student MUST have passed the subject BEFORE current semester
//    - Optionally requires minimum grade
//    → Missing = REGISTRATION BLOCKED
//
// 2. PARALLEL (Song hành / Corequisite):
//    - Student must EITHER:
//      a) Have passed the subject before, OR
//      b) Be registering ANY class of that subject in same semester
//    → Missing = REGISTRATION BLOCKED
//
// 3. RECOMMENDED (Khuyến nghị):
//    - Advisory only
//    → Missing = WARNING, registration proceeds
func CheckSubjectPrerequisites(
	targetSubjectID SubjectID,
	targetSemester SemesterID,
	completedSubjects Bitmask64,
	registeringSubjects Bitmask64,
	prereqSpec SubjectPrerequisiteSpec,
) PrerequisiteCheckResult {
	result := PrerequisiteCheckResult{
		TargetSubjectIndex: prereqSpec.SubjectIndex,
		TargetSubjectID:    targetSubjectID,
		MissingRequired:    make([]MissingPrerequisite, 0),
		MissingParallel:    make([]MissingPrerequisite, 0),
		MissingRecommended: make([]MissingPrerequisite, 0),
	}

	// Check each prerequisite type
	checkRequired(completedSubjects, &prereqSpec, &result)
	checkParallel(completedSubjects, registeringSubjects, &prereqSpec, &result)
	checkRecommended(completedSubjects, &prereqSpec, &result)

	return result
}

// checkRequired validates required (tiên quyết) prerequisites.
//
// RULE: Student MUST have completed ALL required prerequisites BEFORE current semester.
// Registering in the same semester does NOT satisfy required prerequisites.
func checkRequired(
	completedSubjects Bitmask64,
	prereqSpec *SubjectPrerequisiteSpec,
	result *PrerequisiteCheckResult,
) {
	for _, prereq := range prereqSpec.Required {
		// Required must be COMPLETED, not just registering
		if !completedSubjects.Has(uint8(prereq.SubjectIndex)) {
			result.MissingRequired = append(result.MissingRequired, MissingPrerequisite{
				SubjectIndex:  prereq.SubjectIndex,
				SubjectID:     prereq.SubjectID,
				RequiredGrade: prereq.MinGrade,
				ActualGrade:   GradeNotTaken,
				Type:          PrereqTypeRequired,
			})
		}
	}
}

// checkParallel validates parallel (song hành / corequisite) prerequisites.
//
// RULE: Student must EITHER:
// - Have completed the subject BEFORE current semester, OR
// - Be registering ANY class of that subject in the SAME semester
//
// CRITICAL: Different classes of the same subject count as satisfying the corequisite.
// Example: Student registering Class A1 of Subject A satisfies corequisite for Subject A,
// even if prerequisites specify a different class.
func checkParallel(
	completedSubjects Bitmask64,
	registeringSubjects Bitmask64,
	prereqSpec *SubjectPrerequisiteSpec,
	result *PrerequisiteCheckResult,
) {
	// Combined mask = completed OR registering
	combinedMask := completedSubjects.Union(registeringSubjects)

	for _, prereq := range prereqSpec.Parallel {
		// Parallel can be satisfied by completed OR registering
		if !combinedMask.Has(uint8(prereq.SubjectIndex)) {
			result.MissingParallel = append(result.MissingParallel, MissingPrerequisite{
				SubjectIndex:  prereq.SubjectIndex,
				SubjectID:     prereq.SubjectID,
				RequiredGrade: prereq.MinGrade,
				ActualGrade:   GradeNotTaken,
				Type:          PrereqTypeParallel,
			})
		}
	}
}

// checkRecommended validates recommended (khuyến nghị) prerequisites.
//
// RULE: These are advisory only. Missing recommendations generate warnings
// but do NOT block registration.
func checkRecommended(
	completedSubjects Bitmask64,
	prereqSpec *SubjectPrerequisiteSpec,
	result *PrerequisiteCheckResult,
) {
	for _, prereq := range prereqSpec.Recommended {
		// Recommended only checks completion (not registering)
		if !completedSubjects.Has(uint8(prereq.SubjectIndex)) {
			result.MissingRecommended = append(result.MissingRecommended, MissingPrerequisite{
				SubjectIndex:  prereq.SubjectIndex,
				SubjectID:     prereq.SubjectID,
				RequiredGrade: prereq.MinGrade,
				ActualGrade:   GradeNotTaken,
				Type:          PrereqTypeRecommended,
			})
		}
	}
}

// ============================================================================
// Alternative API with Facts struct
// ============================================================================

// CheckPrerequisitesWithFacts evaluates prerequisites using a PrerequisiteFacts struct.
// This is a convenience wrapper around CheckSubjectPrerequisites.
func CheckPrerequisitesWithFacts(facts PrerequisiteFacts) PrerequisiteCheckResult {
	return CheckSubjectPrerequisites(
		facts.TargetClass.SubjectID,
		facts.TargetClass.SemesterID,
		facts.AcademicState.CompletedMask,
		facts.CurrentRegistration.RegisteringMask,
		facts.PrereqSpec,
	)
}

// ============================================================================
// Fast Bitmask-based Prerequisite Checking
// ============================================================================

// CheckPrerequisitesFast performs a quick bitmask-based prerequisite check.
// This is an O(1) operation that can quickly reject obviously invalid requests.
//
// Use this for:
// - High-throughput scenarios where most requests are expected to fail
// - Pre-filtering before detailed check
// - Batch processing
//
// Returns true if ALL prerequisites are potentially satisfied.
// Note: This doesn't check minimum grades - use CheckSubjectPrerequisites for full validation.
func CheckPrerequisitesFast(
	completedSubjects Bitmask64,
	registeringSubjects Bitmask64,
	prereqSpec *SubjectPrerequisiteSpec,
) bool {
	// Quick check: all required prerequisites must be completed
	if !completedSubjects.HasAll(prereqSpec.RequiredMask) {
		return false
	}

	// Quick check: all parallel prerequisites must be completed OR registering
	combinedMask := completedSubjects.Union(registeringSubjects)
	if !combinedMask.HasAll(prereqSpec.ParallelMask) {
		return false
	}

	// Recommended prerequisites don't block registration
	return true
}

// ============================================================================
// Batch Checking
// ============================================================================

// BatchCheckPrerequisites checks prerequisites for multiple subjects at once.
// This is more efficient than calling CheckSubjectPrerequisites multiple times
// because it reuses the student state across all checks.
func BatchCheckPrerequisites(
	academicState StudentAcademicState,
	currentReg SemesterRegistration,
	subjects []SubjectPrerequisiteSpec,
) []PrerequisiteCheckResult {
	results := make([]PrerequisiteCheckResult, len(subjects))

	for i, spec := range subjects {
		results[i] = CheckSubjectPrerequisites(
			spec.SubjectID,
			currentReg.SemesterID,
			academicState.CompletedMask,
			currentReg.RegisteringMask,
			spec,
		)
	}

	return results
}

// ============================================================================
// With Grade Checking
// ============================================================================

// CheckSubjectPrerequisitesWithGrades performs full prerequisite checking
// including minimum grade requirements.
//
// This is more expensive than the basic check because it looks up individual grades.
func CheckSubjectPrerequisitesWithGrades(
	targetSubjectID SubjectID,
	academicState *StudentAcademicState,
	currentReg *SemesterRegistration,
	prereqSpec *SubjectPrerequisiteSpec,
) PrerequisiteCheckResult {
	result := PrerequisiteCheckResult{
		TargetSubjectIndex: prereqSpec.SubjectIndex,
		TargetSubjectID:    targetSubjectID,
		MissingRequired:    make([]MissingPrerequisite, 0),
		MissingParallel:    make([]MissingPrerequisite, 0),
		MissingRecommended: make([]MissingPrerequisite, 0),
	}

	// Check required with grade validation
	for _, prereq := range prereqSpec.Required {
		if prereq.MinGrade == GradeD || prereq.MinGrade == 0 {
			// Just need to pass (any passing grade)
			if !academicState.HasCompleted(prereq.SubjectIndex) {
				result.MissingRequired = append(result.MissingRequired, MissingPrerequisite{
					SubjectIndex:  prereq.SubjectIndex,
					SubjectID:     prereq.SubjectID,
					RequiredGrade: prereq.MinGrade,
					ActualGrade:   academicState.GetGrade(prereq.SubjectIndex),
					Type:          PrereqTypeRequired,
				})
			}
		} else {
			// Need specific minimum grade
			if !academicState.HasCompletedWithGrade(prereq.SubjectIndex, prereq.MinGrade) {
				result.MissingRequired = append(result.MissingRequired, MissingPrerequisite{
					SubjectIndex:  prereq.SubjectIndex,
					SubjectID:     prereq.SubjectID,
					RequiredGrade: prereq.MinGrade,
					ActualGrade:   academicState.GetGrade(prereq.SubjectIndex),
					Type:          PrereqTypeRequired,
				})
			}
		}
	}

	// Check parallel
	for _, prereq := range prereqSpec.Parallel {
		completed := academicState.HasCompleted(prereq.SubjectIndex)
		registering := currentReg.IsRegistering(prereq.SubjectIndex)

		if !completed && !registering {
			result.MissingParallel = append(result.MissingParallel, MissingPrerequisite{
				SubjectIndex:  prereq.SubjectIndex,
				SubjectID:     prereq.SubjectID,
				RequiredGrade: prereq.MinGrade,
				ActualGrade:   academicState.GetGrade(prereq.SubjectIndex),
				Type:          PrereqTypeParallel,
			})
		}
	}

	// Check recommended
	for _, prereq := range prereqSpec.Recommended {
		if !academicState.HasCompleted(prereq.SubjectIndex) {
			result.MissingRecommended = append(result.MissingRecommended, MissingPrerequisite{
				SubjectIndex:  prereq.SubjectIndex,
				SubjectID:     prereq.SubjectID,
				RequiredGrade: prereq.MinGrade,
				ActualGrade:   academicState.GetGrade(prereq.SubjectIndex),
				Type:          PrereqTypeRecommended,
			})
		}
	}

	return result
}
