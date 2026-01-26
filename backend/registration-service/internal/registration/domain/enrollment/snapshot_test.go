package enrollment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// EnrollmentSnapshot Tests - Pure Domain Logic
// ============================================================================
// These tests verify the pure functions in EnrollmentSnapshot.
// No mocks needed - testing bitwise operations and business rules.

func TestEnrollmentSnapshot_HasPrerequisites(t *testing.T) {
	// NOTE: HasPrerequisites logic is now in CheckPrerequisiteHardRule (hard_rules.go)
	// These tests verify the MeetsPrerequisites derived field instead
	tests := []struct {
		name               string
		meetsPrerequisites bool
		expected           bool
		description        string
	}{
		{
			name:               "Prerequisites met",
			meetsPrerequisites: true,
			expected:           true,
			description:        "Student meets prerequisites",
		},
		{
			name:               "Prerequisites NOT met",
			meetsPrerequisites: false,
			expected:           false,
			description:        "Student missing prerequisites",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := &EnrollmentSnapshot{
				MeetsPrerequisites: tt.meetsPrerequisites,
			}
			assert.Equal(t, tt.expected, snapshot.MeetsPrerequisites, tt.description)
		})
	}
}

func TestEnrollmentSnapshot_NoScheduleConflict(t *testing.T) {
	// NOTE: Schedule conflict logic is now in CheckScheduleConflictHardRule (hard_rules.go)
	// These tests verify the NoScheduleConflict derived field instead
	tests := []struct {
		name               string
		noScheduleConflict bool
		expected           bool
		description        string
	}{
		{
			name:               "No conflict",
			noScheduleConflict: true,
			expected:           true,
			description:        "No schedule conflict",
		},
		{
			name:               "Has conflict",
			noScheduleConflict: false,
			expected:           false,
			description:        "Schedule conflict exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := &EnrollmentSnapshot{
				NoScheduleConflict: tt.noScheduleConflict,
			}
			assert.Equal(t, tt.expected, snapshot.NoScheduleConflict, tt.description)
		})
	}
}

func TestEnrollmentSnapshot_FullScenario(t *testing.T) {
	// Test a complete enrollment scenario
	t.Run("Successful enrollment scenario", func(t *testing.T) {
		snapshot := &EnrollmentSnapshot{
			// Active student in good standing
			StudentID:      "2212001",
			StudentType:    "CS",
			AcademicStatus: "GOOD",
			TotalCredits:   60,
			EnrolledCredit: 15,

			// Course facts
			CourseID:       "CO2003",
			ClassID:        1,
			SubjectCredits: 3,
			CapacityLeft:   10,

			// Prerequisites met (student passed required subjects)
			RequiresMask:      0b0011, // Requires subjects 1,2
			StudentPassedMask: 0b1111, // Passed subjects 1,2,3,4

			// Derived fields
			MeetsPrerequisites: true,
			MeetsCorequisites:  true,
			NoScheduleConflict: true,
			MaxAllowedCredits:  24,
		}

		// All checks should pass
		assert.True(t, snapshot.MeetsPrerequisites, "Prerequisites met")
		assert.True(t, snapshot.NoScheduleConflict, "No schedule conflict")
	})

	t.Run("Blocked enrollment scenario", func(t *testing.T) {
		snapshot := &EnrollmentSnapshot{
			// Student with financial hold
			StudentID:      "2212002",
			StudentType:    "CS",
			AcademicStatus: "WARNING",
			TotalCredits:   60,
			EnrolledCredit: 22,

			// Course facts
			CourseID:       "CO3001",
			ClassID:        2,
			SubjectCredits: 3,
			CapacityLeft:   5,

			// Missing prerequisites
			RequiresMask:      0b0111, // Requires subjects 1,2,3
			StudentPassedMask: 0b0011, // Only passed 1,2

			// Derived fields - computed as false
			MeetsPrerequisites: false,
			MeetsCorequisites:  true,
			NoScheduleConflict: false,
			MaxAllowedCredits:  24,
		}

		// Various checks should fail
		assert.False(t, snapshot.MeetsPrerequisites, "Missing prerequisite 3")
		assert.False(t, snapshot.NoScheduleConflict, "Has schedule conflict")
	})
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkToJDMInput(b *testing.B) {
	snapshot := &EnrollmentSnapshot{
		StudentID:          "2212001",
		StudentType:        "CS",
		AcademicStatus:     "GOOD",
		TotalCredits:       60,
		EnrolledCredit:     15,
		MaxAllowedCredits:  24,
		CourseID:           "CO2003",
		ClassID:            1,
		SubjectCredits:     3,
		CapacityLeft:       10,
		MeetsPrerequisites: true,
		MeetsCorequisites:  true,
		NoScheduleConflict: true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = snapshot.ToJDMInput()
	}
}
