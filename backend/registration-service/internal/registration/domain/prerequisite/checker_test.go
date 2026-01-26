package prerequisite

import (
	"testing"
)

// ============================================================================
// Test Data Setup
// ============================================================================

// Subject indices for testing
const (
	idxMath101      SubjectIndex = 0  // Basic Math
	idxMath201      SubjectIndex = 1  // Advanced Math
	idxPhysics101   SubjectIndex = 2  // Basic Physics
	idxPhysics201   SubjectIndex = 3  // Advanced Physics
	idxCS101        SubjectIndex = 4  // Intro to CS
	idxCS201        SubjectIndex = 5  // Data Structures
	idxCS301        SubjectIndex = 6  // Algorithms
	idxCS401        SubjectIndex = 7  // Software Engineering
	idxLab101       SubjectIndex = 8  // Lab component
	idxProject      SubjectIndex = 9  // Project course
)

// Helper to create a completed subjects mask
func completedMask(indices ...SubjectIndex) Bitmask64 {
	var mask Bitmask64
	for _, idx := range indices {
		mask.Set(uint8(idx))
	}
	return mask
}

// Helper to create a registering subjects mask
func registeringMask(indices ...SubjectIndex) Bitmask64 {
	return completedMask(indices...)
}

// ============================================================================
// Table-Driven Tests for Required Prerequisites
// ============================================================================

func TestCheckSubjectPrerequisites_Required(t *testing.T) {
	tests := []struct {
		name            string
		completed       []SubjectIndex
		registering     []SubjectIndex
		required        []SinglePrerequisite
		wantMissing     int
		wantDecision    RegistrationDecision
	}{
		{
			name:         "no required prerequisites",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxCS401},
			required:     []SinglePrerequisite{},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "all required met",
			completed:    []SubjectIndex{idxCS101, idxCS201, idxCS301},
			registering:  []SubjectIndex{idxCS401},
			required:     []SinglePrerequisite{{SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "one required not completed",
			completed:    []SubjectIndex{idxCS101, idxCS201},
			registering:  []SubjectIndex{idxCS401},
			required:     []SinglePrerequisite{{SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
			wantMissing:  1,
			wantDecision: DecisionFail,
		},
		{
			name:         "all required missing",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxCS401},
			required:     []SinglePrerequisite{{SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
			wantMissing:  2,
			wantDecision: DecisionFail,
		},
		{
			name:        "registering does NOT satisfy required - CRITICAL RULE",
			completed:   []SubjectIndex{},
			registering: []SubjectIndex{idxCS401, idxCS301}, // registering prereq doesn't count
			required:    []SinglePrerequisite{{SubjectIndex: idxCS301}},
			wantMissing: 1,
			wantDecision: DecisionFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := SubjectPrerequisiteSpec{
				SubjectIndex: idxCS401,
				SubjectID:    "CS401",
				Required:     tt.required,
			}
			spec.PrecomputeMasks()

			result := CheckSubjectPrerequisites(
				"CS401",
				"2024-1",
				completedMask(tt.completed...),
				registeringMask(tt.registering...),
				spec,
			)

			if len(result.MissingRequired) != tt.wantMissing {
				t.Errorf("MissingRequired count = %d, want %d", len(result.MissingRequired), tt.wantMissing)
			}

			decision := EvaluatePrerequisiteResult(result)
			if decision != tt.wantDecision {
				t.Errorf("Decision = %v, want %v", decision, tt.wantDecision)
			}
		})
	}
}

// ============================================================================
// Table-Driven Tests for Parallel Prerequisites (Corequisites)
// ============================================================================

func TestCheckSubjectPrerequisites_Parallel(t *testing.T) {
	tests := []struct {
		name         string
		completed    []SubjectIndex
		registering  []SubjectIndex
		parallel     []SinglePrerequisite
		wantMissing  int
		wantDecision RegistrationDecision
	}{
		{
			name:         "no parallel prerequisites",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxPhysics201},
			parallel:     []SinglePrerequisite{},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "parallel met by completion",
			completed:    []SubjectIndex{idxLab101},
			registering:  []SubjectIndex{idxPhysics201},
			parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101}},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "parallel met by same-semester registration - COREQUISITE",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxPhysics201, idxLab101}, // registering both
			parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101}},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "parallel missing - not completed and not registering",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxPhysics201},
			parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101}},
			wantMissing:  1,
			wantDecision: DecisionFail,
		},
		{
			name:         "multiple parallel - one completed, one registering",
			completed:    []SubjectIndex{idxMath101},
			registering:  []SubjectIndex{idxPhysics201, idxLab101},
			parallel:     []SinglePrerequisite{{SubjectIndex: idxMath101}, {SubjectIndex: idxLab101}},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "multiple parallel - one missing",
			completed:    []SubjectIndex{idxMath101},
			registering:  []SubjectIndex{idxPhysics201},
			parallel:     []SinglePrerequisite{{SubjectIndex: idxMath101}, {SubjectIndex: idxLab101}},
			wantMissing:  1,
			wantDecision: DecisionFail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := SubjectPrerequisiteSpec{
				SubjectIndex: idxPhysics201,
				SubjectID:    "Physics201",
				Parallel:     tt.parallel,
			}
			spec.PrecomputeMasks()

			result := CheckSubjectPrerequisites(
				"Physics201",
				"2024-1",
				completedMask(tt.completed...),
				registeringMask(tt.registering...),
				spec,
			)

			if len(result.MissingParallel) != tt.wantMissing {
				t.Errorf("MissingParallel count = %d, want %d", len(result.MissingParallel), tt.wantMissing)
			}

			decision := EvaluatePrerequisiteResult(result)
			if decision != tt.wantDecision {
				t.Errorf("Decision = %v, want %v", decision, tt.wantDecision)
			}
		})
	}
}

// ============================================================================
// Table-Driven Tests for Recommended Prerequisites
// ============================================================================

func TestCheckSubjectPrerequisites_Recommended(t *testing.T) {
	tests := []struct {
		name         string
		completed    []SubjectIndex
		registering  []SubjectIndex
		recommended  []SinglePrerequisite
		wantMissing  int
		wantDecision RegistrationDecision
	}{
		{
			name:         "no recommended prerequisites",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxProject},
			recommended:  []SinglePrerequisite{},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "recommended met",
			completed:    []SubjectIndex{idxCS301},
			registering:  []SubjectIndex{idxProject},
			recommended:  []SinglePrerequisite{{SubjectIndex: idxCS301}},
			wantMissing:  0,
			wantDecision: DecisionPass,
		},
		{
			name:         "recommended missing - passes with warning",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxProject},
			recommended:  []SinglePrerequisite{{SubjectIndex: idxCS301}},
			wantMissing:  1,
			wantDecision: DecisionPassWithWarning,
		},
		{
			name:         "multiple recommended missing",
			completed:    []SubjectIndex{},
			registering:  []SubjectIndex{idxProject},
			recommended:  []SinglePrerequisite{{SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
			wantMissing:  2,
			wantDecision: DecisionPassWithWarning,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := SubjectPrerequisiteSpec{
				SubjectIndex: idxProject,
				SubjectID:    "Project",
				Recommended:  tt.recommended,
			}
			spec.PrecomputeMasks()

			result := CheckSubjectPrerequisites(
				"Project",
				"2024-1",
				completedMask(tt.completed...),
				registeringMask(tt.registering...),
				spec,
			)

			if len(result.MissingRecommended) != tt.wantMissing {
				t.Errorf("MissingRecommended count = %d, want %d", len(result.MissingRecommended), tt.wantMissing)
			}

			decision := EvaluatePrerequisiteResult(result)
			if decision != tt.wantDecision {
				t.Errorf("Decision = %v, want %v", decision, tt.wantDecision)
			}
		})
	}
}

// ============================================================================
// Table-Driven Tests for Mixed Prerequisites
// ============================================================================

func TestCheckSubjectPrerequisites_Mixed(t *testing.T) {
	tests := []struct {
		name             string
		completed        []SubjectIndex
		registering      []SubjectIndex
		required         []SinglePrerequisite
		parallel         []SinglePrerequisite
		recommended      []SinglePrerequisite
		wantMissingReq   int
		wantMissingPar   int
		wantMissingRec   int
		wantDecision     RegistrationDecision
	}{
		{
			name:           "all types satisfied",
			completed:      []SubjectIndex{idxCS101, idxCS201, idxMath101},
			registering:    []SubjectIndex{idxCS401, idxLab101},
			required:       []SinglePrerequisite{{SubjectIndex: idxCS101}, {SubjectIndex: idxCS201}},
			parallel:       []SinglePrerequisite{{SubjectIndex: idxLab101}},
			recommended:    []SinglePrerequisite{{SubjectIndex: idxMath101}},
			wantMissingReq: 0,
			wantMissingPar: 0,
			wantMissingRec: 0,
			wantDecision:   DecisionPass,
		},
		{
			name:           "required fails - overrides all",
			completed:      []SubjectIndex{idxCS201},
			registering:    []SubjectIndex{idxCS401, idxLab101},
			required:       []SinglePrerequisite{{SubjectIndex: idxCS101}}, // missing
			parallel:       []SinglePrerequisite{{SubjectIndex: idxLab101}},
			recommended:    []SinglePrerequisite{{SubjectIndex: idxMath101}},
			wantMissingReq: 1,
			wantMissingPar: 0,
			wantMissingRec: 1,
			wantDecision:   DecisionFail,
		},
		{
			name:           "parallel fails - blocks registration",
			completed:      []SubjectIndex{idxCS101, idxCS201},
			registering:    []SubjectIndex{idxCS401}, // NOT registering Lab101
			required:       []SinglePrerequisite{{SubjectIndex: idxCS101}},
			parallel:       []SinglePrerequisite{{SubjectIndex: idxLab101}}, // missing
			recommended:    []SinglePrerequisite{},
			wantMissingReq: 0,
			wantMissingPar: 1,
			wantMissingRec: 0,
			wantDecision:   DecisionFail,
		},
		{
			name:           "only recommended missing - passes with warning",
			completed:      []SubjectIndex{idxCS101, idxCS201, idxLab101},
			registering:    []SubjectIndex{idxCS401},
			required:       []SinglePrerequisite{{SubjectIndex: idxCS101}},
			parallel:       []SinglePrerequisite{{SubjectIndex: idxLab101}}, // completed
			recommended:    []SinglePrerequisite{{SubjectIndex: idxMath101}},
			wantMissingReq: 0,
			wantMissingPar: 0,
			wantMissingRec: 1,
			wantDecision:   DecisionPassWithWarning,
		},
		{
			name:           "complex: parallel met by concurrent registration",
			completed:      []SubjectIndex{idxCS101, idxCS201},
			registering:    []SubjectIndex{idxCS401, idxLab101, idxPhysics101},
			required:       []SinglePrerequisite{{SubjectIndex: idxCS101}, {SubjectIndex: idxCS201}},
			parallel:       []SinglePrerequisite{{SubjectIndex: idxLab101}, {SubjectIndex: idxPhysics101}},
			recommended:    []SinglePrerequisite{},
			wantMissingReq: 0,
			wantMissingPar: 0,
			wantMissingRec: 0,
			wantDecision:   DecisionPass,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := SubjectPrerequisiteSpec{
				SubjectIndex: idxCS401,
				SubjectID:    "CS401",
				Required:     tt.required,
				Parallel:     tt.parallel,
				Recommended:  tt.recommended,
			}
			spec.PrecomputeMasks()

			result := CheckSubjectPrerequisites(
				"CS401",
				"2024-1",
				completedMask(tt.completed...),
				registeringMask(tt.registering...),
				spec,
			)

			if len(result.MissingRequired) != tt.wantMissingReq {
				t.Errorf("MissingRequired = %d, want %d", len(result.MissingRequired), tt.wantMissingReq)
			}
			if len(result.MissingParallel) != tt.wantMissingPar {
				t.Errorf("MissingParallel = %d, want %d", len(result.MissingParallel), tt.wantMissingPar)
			}
			if len(result.MissingRecommended) != tt.wantMissingRec {
				t.Errorf("MissingRecommended = %d, want %d", len(result.MissingRecommended), tt.wantMissingRec)
			}

			decision := EvaluatePrerequisiteResult(result)
			if decision != tt.wantDecision {
				t.Errorf("Decision = %v, want %v", decision, tt.wantDecision)
			}
		})
	}
}

// ============================================================================
// Test: Same-Semester Corequisite via Different Class
// ============================================================================
// CRITICAL TEST: Verifies that registering ANY class of a subject satisfies corequisites

func TestCheckSubjectPrerequisites_CorequisiteViaDifferentClass(t *testing.T) {
	// Scenario:
	// - Physics201 requires Lab101 as corequisite
	// - Student registers Physics201 (Class P201-A)
	// - Student also registers Lab101 (Class L101-B) - different class
	// - The corequisite should be satisfied because both SUBJECTS are being registered

	t.Run("corequisite satisfied by registering different class of same subject", func(t *testing.T) {
		// Lab101 subject index is in the registering mask
		// The actual CLASS doesn't matter - only the SUBJECT matters
		spec := SubjectPrerequisiteSpec{
			SubjectIndex: idxPhysics201,
			SubjectID:    "Physics201",
			Parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101, SubjectID: "Lab101"}},
		}
		spec.PrecomputeMasks()

		// Student is registering Physics201 AND Lab101 (via any class)
		// Both subjects are in the registering mask
		result := CheckSubjectPrerequisites(
			"Physics201",
			"2024-1",
			completedMask(),                             // nothing completed
			registeringMask(idxPhysics201, idxLab101), // registering both subjects
			spec,
		)

		// Should pass - corequisite satisfied by concurrent registration
		if len(result.MissingParallel) != 0 {
			t.Errorf("Expected no missing parallel, got %d", len(result.MissingParallel))
		}

		decision := EvaluatePrerequisiteResult(result)
		if decision != DecisionPass {
			t.Errorf("Expected PASS, got %v", decision)
		}
	})

	t.Run("corequisite NOT satisfied - only target subject registered", func(t *testing.T) {
		spec := SubjectPrerequisiteSpec{
			SubjectIndex: idxPhysics201,
			SubjectID:    "Physics201",
			Parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101, SubjectID: "Lab101"}},
		}
		spec.PrecomputeMasks()

		// Student only registers Physics201, NOT Lab101
		result := CheckSubjectPrerequisites(
			"Physics201",
			"2024-1",
			completedMask(),                  // nothing completed
			registeringMask(idxPhysics201), // only Physics201
			spec,
		)

		// Should fail - corequisite NOT satisfied
		if len(result.MissingParallel) != 1 {
			t.Errorf("Expected 1 missing parallel, got %d", len(result.MissingParallel))
		}

		decision := EvaluatePrerequisiteResult(result)
		if decision != DecisionFail {
			t.Errorf("Expected FAIL, got %v", decision)
		}
	})
}

// ============================================================================
// Test: Fast Prerequisite Checking
// ============================================================================

func TestCheckPrerequisitesFast(t *testing.T) {
	tests := []struct {
		name       string
		completed  []SubjectIndex
		registering []SubjectIndex
		spec       SubjectPrerequisiteSpec
		want       bool
	}{
		{
			name:        "all satisfied",
			completed:   []SubjectIndex{idxCS101, idxCS201},
			registering: []SubjectIndex{idxCS401, idxLab101},
			spec: SubjectPrerequisiteSpec{
				Required: []SinglePrerequisite{{SubjectIndex: idxCS101}},
				Parallel: []SinglePrerequisite{{SubjectIndex: idxLab101}},
			},
			want: true,
		},
		{
			name:        "required missing",
			completed:   []SubjectIndex{idxCS201},
			registering: []SubjectIndex{idxCS401},
			spec: SubjectPrerequisiteSpec{
				Required: []SinglePrerequisite{{SubjectIndex: idxCS101}},
			},
			want: false,
		},
		{
			name:        "parallel missing",
			completed:   []SubjectIndex{idxCS101},
			registering: []SubjectIndex{idxCS401},
			spec: SubjectPrerequisiteSpec{
				Parallel: []SinglePrerequisite{{SubjectIndex: idxLab101}},
			},
			want: false,
		},
		{
			name:        "parallel met by registration",
			completed:   []SubjectIndex{},
			registering: []SubjectIndex{idxCS401, idxLab101},
			spec: SubjectPrerequisiteSpec{
				Parallel: []SinglePrerequisite{{SubjectIndex: idxLab101}},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.spec.PrecomputeMasks()

			got := CheckPrerequisitesFast(
				completedMask(tt.completed...),
				registeringMask(tt.registering...),
				&tt.spec,
			)

			if got != tt.want {
				t.Errorf("CheckPrerequisitesFast() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ============================================================================
// Benchmarks
// ============================================================================

func BenchmarkCheckSubjectPrerequisites(b *testing.B) {
	spec := SubjectPrerequisiteSpec{
		SubjectIndex: idxCS401,
		SubjectID:    "CS401",
		Required:     []SinglePrerequisite{{SubjectIndex: idxCS101}, {SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
		Parallel:     []SinglePrerequisite{{SubjectIndex: idxLab101}},
		Recommended:  []SinglePrerequisite{{SubjectIndex: idxMath101}},
	}
	spec.PrecomputeMasks()

	completed := completedMask(idxCS101, idxCS201, idxCS301, idxMath101)
	registering := registeringMask(idxCS401, idxLab101)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CheckSubjectPrerequisites("CS401", "2024-1", completed, registering, spec)
	}
}

func BenchmarkCheckPrerequisitesFast(b *testing.B) {
	spec := SubjectPrerequisiteSpec{
		Required: []SinglePrerequisite{{SubjectIndex: idxCS101}, {SubjectIndex: idxCS201}, {SubjectIndex: idxCS301}},
		Parallel: []SinglePrerequisite{{SubjectIndex: idxLab101}},
	}
	spec.PrecomputeMasks()

	completed := completedMask(idxCS101, idxCS201, idxCS301)
	registering := registeringMask(idxCS401, idxLab101)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CheckPrerequisitesFast(completed, registering, &spec)
	}
}

func BenchmarkEvaluatePrerequisiteResult(b *testing.B) {
	result := PrerequisiteCheckResult{
		MissingRequired:    []MissingPrerequisite{},
		MissingParallel:    []MissingPrerequisite{},
		MissingRecommended: []MissingPrerequisite{{SubjectIndex: idxMath101}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = EvaluatePrerequisiteResult(result)
	}
}
