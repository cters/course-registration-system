package prerequisite

// ============================================================================
// Prerequisite Facts - Input Data for Evaluation
// ============================================================================

// CompletedSubject represents a subject the student has completed
type CompletedSubject struct {
	SubjectIndex SubjectIndex
	SubjectID    SubjectID
	Grade        Grade
}

// StudentAcademicState contains a student's completed subjects.
// This is computed once per registration request from auth service.
type StudentAcademicState struct {
	// CompletedSubjects maps SubjectIndex → Grade for all passed subjects
	// Only includes subjects with Grade >= GradePassMin
	CompletedSubjects map[SubjectIndex]Grade

	// CompletedMask is a precomputed bitmask of all completed subject indices
	// Used for fast O(1) subset checking
	CompletedMask Bitmask64
}

// NewStudentAcademicState creates a StudentAcademicState from raw data
func NewStudentAcademicState(completed []CompletedSubject) StudentAcademicState {
	state := StudentAcademicState{
		CompletedSubjects: make(map[SubjectIndex]Grade, len(completed)),
	}

	for _, subj := range completed {
		if subj.Grade.IsPassed() {
			state.CompletedSubjects[subj.SubjectIndex] = subj.Grade
			state.CompletedMask.Set(uint8(subj.SubjectIndex))
		}
	}

	return state
}

// NewStudentAcademicStateFromMap creates a StudentAcademicState from a map
func NewStudentAcademicStateFromMap(completed map[SubjectIndex]Grade) StudentAcademicState {
	state := StudentAcademicState{
		CompletedSubjects: make(map[SubjectIndex]Grade, len(completed)),
	}

	for idx, grade := range completed {
		if grade.IsPassed() {
			state.CompletedSubjects[idx] = grade
			state.CompletedMask.Set(uint8(idx))
		}
	}

	return state
}

// HasCompleted checks if student has completed a subject (any passing grade)
func (s *StudentAcademicState) HasCompleted(subjectIndex SubjectIndex) bool {
	return s.CompletedMask.Has(uint8(subjectIndex))
}

// HasCompletedWithGrade checks if student completed a subject with minimum grade
func (s *StudentAcademicState) HasCompletedWithGrade(subjectIndex SubjectIndex, minGrade Grade) bool {
	grade, exists := s.CompletedSubjects[subjectIndex]
	if !exists {
		return false
	}
	return grade.MeetsMinimum(minGrade)
}

// GetGrade returns the grade for a subject, or GradeNotTaken if not completed
func (s *StudentAcademicState) GetGrade(subjectIndex SubjectIndex) Grade {
	if grade, exists := s.CompletedSubjects[subjectIndex]; exists {
		return grade
	}
	return GradeNotTaken
}

// ============================================================================
// Current Semester Registration Context
// ============================================================================

// RegisteringClass represents a class being registered in the same semester
type RegisteringClass struct {
	ClassID      ClassID
	SubjectIndex SubjectIndex
	SubjectID    SubjectID
}

// SemesterRegistration contains subjects being registered in the current semester.
// This is derived from the student's selected classes.
//
// CRITICAL: A student may register DIFFERENT CLASSES of the SAME SUBJECT
// (parallel sections). The prerequisite check only cares about SUBJECTS.
type SemesterRegistration struct {
	// SemesterID identifies the current semester
	SemesterID SemesterID

	// RegisteringSubjects maps SubjectIndex → true for all subjects being registered
	RegisteringSubjects map[SubjectIndex]bool

	// RegisteringMask is a precomputed bitmask of all registering subject indices
	RegisteringMask Bitmask64
}

// NewSemesterRegistration creates a SemesterRegistration from selected classes
func NewSemesterRegistration(semesterID SemesterID, classes []RegisteringClass) SemesterRegistration {
	reg := SemesterRegistration{
		SemesterID:          semesterID,
		RegisteringSubjects: make(map[SubjectIndex]bool, len(classes)),
	}

	for _, class := range classes {
		reg.RegisteringSubjects[class.SubjectIndex] = true
		reg.RegisteringMask.Set(uint8(class.SubjectIndex))
	}

	return reg
}

// NewSemesterRegistrationFromIndices creates a SemesterRegistration from subject indices
func NewSemesterRegistrationFromIndices(semesterID SemesterID, indices []SubjectIndex) SemesterRegistration {
	reg := SemesterRegistration{
		SemesterID:          semesterID,
		RegisteringSubjects: make(map[SubjectIndex]bool, len(indices)),
	}

	for _, idx := range indices {
		reg.RegisteringSubjects[idx] = true
		reg.RegisteringMask.Set(uint8(idx))
	}

	return reg
}

// IsRegistering checks if a subject is being registered in this semester
func (r *SemesterRegistration) IsRegistering(subjectIndex SubjectIndex) bool {
	return r.RegisteringSubjects[subjectIndex]
}

// ============================================================================
// PrerequisiteFacts - Combined Input for Evaluation
// ============================================================================

// PrerequisiteFacts aggregates all facts needed for prerequisite checking.
// This is the single input to the pure evaluation function.
//
// DESIGN: This struct contains FACTS only, not policies.
// The evaluation function applies policies to these facts.
type PrerequisiteFacts struct {
	// Target class being registered
	TargetClass TargetClass

	// Student's completed subjects (before current semester)
	AcademicState StudentAcademicState

	// Subjects being registered in the same semester
	CurrentRegistration SemesterRegistration

	// Prerequisite rules for the target subject
	PrereqSpec SubjectPrerequisiteSpec
}

// NewPrerequisiteFacts creates a PrerequisiteFacts instance
func NewPrerequisiteFacts(
	target TargetClass,
	academicState StudentAcademicState,
	currentReg SemesterRegistration,
	prereqSpec SubjectPrerequisiteSpec,
) PrerequisiteFacts {
	return PrerequisiteFacts{
		TargetClass:         target,
		AcademicState:       academicState,
		CurrentRegistration: currentReg,
		PrereqSpec:          prereqSpec,
	}
}

// CombinedSubjectMask returns the union of completed and registering subjects.
// This is used for parallel/corequisite checking.
func (f *PrerequisiteFacts) CombinedSubjectMask() Bitmask64 {
	return f.AcademicState.CompletedMask.Union(f.CurrentRegistration.RegisteringMask)
}
