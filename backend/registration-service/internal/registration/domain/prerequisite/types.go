package prerequisite

// ============================================================================
// Domain Types for Subject-Level Prerequisite Checking
// ============================================================================
//
// DOMAIN CONTEXT:
// - Subject (Môn học): Academic unit with prerequisite rules (e.g., CO3001)
// - Course (Khóa học): Offering of subject in a semester
// - Class (Lớp môn học): Concrete class students register into

// SubjectID uniquely identifies a subject (môn học)
type SubjectID string

// SubjectIndex is a stable numeric index for bitmask operations
// Assigned at system startup and remains constant
type SubjectIndex uint8

// SemesterID identifies a semester
type SemesterID string

// ClassID identifies a specific class
type ClassID string

// CourseID identifies a course (subject + semester)
type CourseID string

// ============================================================================
// Grade Types
// ============================================================================

// Grade represents a subject grade (0.0 - 10.0 scale, Vietnamese system)
type Grade float32

const (
	GradeNotTaken Grade = -1   // Subject never taken
	GradeFailed   Grade = 0    // F grade
	GradeD        Grade = 4.0  // D grade (minimum passing)
	GradeC        Grade = 5.5  // C grade
	GradeB        Grade = 7.0  // B grade
	GradeA        Grade = 8.5  // A grade
	GradePassMin  Grade = 4.0  // Minimum passing grade
)

// IsPassed returns true if grade meets minimum passing threshold
func (g Grade) IsPassed() bool {
	return g >= GradePassMin
}

// MeetsMinimum returns true if grade meets or exceeds the minimum
func (g Grade) MeetsMinimum(minGrade Grade) bool {
	return g >= minGrade
}

// String returns a human-readable grade string
func (g Grade) String() string {
	switch {
	case g == GradeNotTaken:
		return "N/A"
	case g >= GradeA:
		return "A"
	case g >= GradeB:
		return "B"
	case g >= GradeC:
		return "C"
	case g >= GradeD:
		return "D"
	default:
		return "F"
	}
}

// ============================================================================
// Prerequisite Types
// ============================================================================

// PrerequisiteType identifies the type of prerequisite relationship
type PrerequisiteType int

const (
	PrereqTypeRequired    PrerequisiteType = iota // Tiên quyết - must pass first
	PrereqTypeParallel                            // Song hành - pass or register together
	PrereqTypeRecommended                         // Khuyến nghị - advisory only
)

// String returns Vietnamese name for prerequisite type
func (t PrerequisiteType) String() string {
	switch t {
	case PrereqTypeRequired:
		return "Tiên quyết"
	case PrereqTypeParallel:
		return "Song hành"
	case PrereqTypeRecommended:
		return "Khuyến nghị"
	default:
		return "Unknown"
	}
}

// ============================================================================
// Subject Prerequisite Specification
// ============================================================================

// SinglePrerequisite represents one prerequisite subject requirement
type SinglePrerequisite struct {
	SubjectIndex SubjectIndex // Index for bitmask operations
	SubjectID    SubjectID    // Human-readable ID for logging
	MinGrade     Grade        // Minimum required grade (default: GradeD)
}

// SubjectPrerequisiteSpec defines all prerequisite rules for a subject.
// This is loaded once at startup and cached in memory.
//
// BUSINESS RULES:
// - Required: ALL must be completed BEFORE current semester
// - Parallel: Must be completed OR registering in SAME semester
// - Recommended: Advisory only, does not block registration
type SubjectPrerequisiteSpec struct {
	// Target subject these rules apply to
	SubjectIndex SubjectIndex
	SubjectID    SubjectID
	SubjectCode  string // e.g., "CO3001"

	// Required prerequisites (Tiên quyết)
	// Student must have completed ALL of these BEFORE current semester
	Required []SinglePrerequisite

	// Parallel prerequisites (Song hành / Corequisite)
	// Student must have completed OR be registering in same semester
	Parallel []SinglePrerequisite

	// Recommended prerequisites (Khuyến nghị)
	// Advisory only - missing generates warning, not failure
	Recommended []SinglePrerequisite

	// Precomputed bitmasks for O(1) operations
	RequiredMask    Bitmask64
	ParallelMask    Bitmask64
	RecommendedMask Bitmask64
}

// PrecomputeMasks calculates bitmasks from prerequisite slices
// Call this after loading prerequisites from database
func (s *SubjectPrerequisiteSpec) PrecomputeMasks() {
	s.RequiredMask = 0
	s.ParallelMask = 0
	s.RecommendedMask = 0

	for _, req := range s.Required {
		s.RequiredMask.Set(uint8(req.SubjectIndex))
	}
	for _, par := range s.Parallel {
		s.ParallelMask.Set(uint8(par.SubjectIndex))
	}
	for _, rec := range s.Recommended {
		s.RecommendedMask.Set(uint8(rec.SubjectIndex))
	}
}

// HasPrerequisites returns true if subject has any blocking prerequisites
func (s *SubjectPrerequisiteSpec) HasPrerequisites() bool {
	return len(s.Required) > 0 || len(s.Parallel) > 0
}

// HasRecommendations returns true if subject has any recommendations
func (s *SubjectPrerequisiteSpec) HasRecommendations() bool {
	return len(s.Recommended) > 0
}

// ============================================================================
// Prerequisite Check Results
// ============================================================================

// MissingPrerequisite describes a single missing prerequisite
type MissingPrerequisite struct {
	SubjectIndex  SubjectIndex     // Index of missing subject
	SubjectID     SubjectID        // ID of missing subject
	RequiredGrade Grade            // Minimum grade required
	ActualGrade   Grade            // Actual grade (GradeNotTaken if not completed)
	Type          PrerequisiteType // Type of prerequisite
}

// PrerequisiteCheckResult contains detailed results of prerequisite checking.
// This is the output of the pure evaluation function.
type PrerequisiteCheckResult struct {
	// Target subject that was checked
	TargetSubjectIndex SubjectIndex
	TargetSubjectID    SubjectID

	// Missing prerequisites by type
	MissingRequired    []MissingPrerequisite // Blocks registration
	MissingParallel    []MissingPrerequisite // Blocks registration
	MissingRecommended []MissingPrerequisite // Warning only
}

// HasMissingRequired returns true if any required prerequisites are missing
func (r *PrerequisiteCheckResult) HasMissingRequired() bool {
	return len(r.MissingRequired) > 0
}

// HasMissingParallel returns true if any parallel prerequisites are missing
func (r *PrerequisiteCheckResult) HasMissingParallel() bool {
	return len(r.MissingParallel) > 0
}

// HasMissingRecommended returns true if any recommended prerequisites are missing
func (r *PrerequisiteCheckResult) HasMissingRecommended() bool {
	return len(r.MissingRecommended) > 0
}

// IsBlocked returns true if registration should be blocked
func (r *PrerequisiteCheckResult) IsBlocked() bool {
	return r.HasMissingRequired() || r.HasMissingParallel()
}

// ============================================================================
// Registration Decision
// ============================================================================

// RegistrationDecision represents the final decision on a registration request
type RegistrationDecision int

const (
	DecisionPass            RegistrationDecision = iota // All prerequisites met
	DecisionPassWithWarning                             // Allowed with advisory warnings
	DecisionFail                                        // Prerequisites not met, blocked
)

// String returns human-readable decision
func (d RegistrationDecision) String() string {
	switch d {
	case DecisionPass:
		return "PASS"
	case DecisionPassWithWarning:
		return "PASS_WITH_WARNING"
	case DecisionFail:
		return "FAIL"
	default:
		return "UNKNOWN"
	}
}

// ============================================================================
// Target Class Information
// ============================================================================

// TargetClass contains information about the class being registered.
// This links class-level registration to subject-level prerequisite rules.
type TargetClass struct {
	ClassID    ClassID
	CourseID   CourseID
	SubjectID  SubjectID
	SemesterID SemesterID

	// Resolved at lookup time
	SubjectIndex SubjectIndex
}
