package schedule

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// ConflictService Integration Tests
// ============================================================================
// These tests verify the ConflictService behavior with realistic scenarios.

func TestConflictService_RealWorldScenarios(t *testing.T) {
	t.Run("Student registering first class - no conflicts", func(t *testing.T) {
		// Student has no existing registrations
		existingSchedules := []*ScheduleBitset{}
		
		// Trying to register for CO2003.L01
		candidate := NewScheduleBitset(1001)
		candidate.SetPeriodRange(2, 1, 3) // Monday 1-3
		candidate.SetWeeksMask(0xFFFF << 34) // Weeks 35-50
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = existingSchedules
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "First class should never conflict")
	})

	t.Run("Same subject different sections - no conflict", func(t *testing.T) {
		// Student registered for CO2003.L01 (Monday 1-3)
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFFFF << 34)
		
		// Trying to register for CO2003.L02 (Monday 4-6) - same subject, different time
		candidate := NewScheduleBitset(1002)
		candidate.SetPeriodRange(2, 4, 6) // Monday 4-6 (adjacent, not overlapping)
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "Adjacent periods should not conflict")
	})

	t.Run("Different days same time - no conflict", func(t *testing.T) {
		// CO2003: Monday 1-3, weeks 35-50
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFFFF << 34)
		
		// CO3001: Tuesday 1-3, weeks 35-50
		candidate := NewScheduleBitset(2001)
		candidate.SetPeriodRange(3, 1, 3) // Tuesday
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "Different days should not conflict")
	})

	t.Run("Overlapping time same day - CONFLICT", func(t *testing.T) {
		// CO2003: Monday 1-4
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 4)
		existing.SetWeeksMask(0xFFFF << 34)
		
		// CO3001: Monday 3-6 - overlaps periods 3,4
		candidate := NewScheduleBitset(2001)
		candidate.SetPeriodRange(2, 3, 6)
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.True(t, hasConflict, "Overlapping periods should conflict")
		
		detail := policy.GetConflictDetail()
		assert.NotNil(t, detail)
		assert.Equal(t, int32(2001), detail.CandidateClassID)
		assert.Equal(t, int32(1001), detail.ConflictClassID)
	})

	t.Run("Same time different weeks - NO conflict", func(t *testing.T) {
		// CO2003: Monday 1-3, weeks 35-42 (first half of semester)
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFF << 34) // Weeks 35-42
		
		// CO3001: Monday 1-3, weeks 43-50 (second half of semester)
		candidate := NewScheduleBitset(2001)
		candidate.SetPeriodRange(2, 1, 3)
		candidate.SetWeeksMask(0xFF << 42) // Weeks 43-50
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "Non-overlapping weeks should not conflict")
	})

	t.Run("Change class - exclude old class from conflict check", func(t *testing.T) {
		// Student registered for:
		// - CO2003.L01: Monday 1-3 (class 1001)
		// - CO3001.L01: Wednesday 4-6 (class 2001)
		existing1 := NewScheduleBitset(1001)
		existing1.SetPeriodRange(2, 1, 3)
		existing1.SetWeeksMask(0xFFFF << 34)
		
		existing2 := NewScheduleBitset(2001)
		existing2.SetPeriodRange(4, 4, 6)
		existing2.SetWeeksMask(0xFFFF << 34)
		
		// Changing from CO2003.L01 to CO2003.L02 (Monday 1-3, same time)
		// Should NOT conflict because we exclude class 1001
		candidate := NewScheduleBitset(1002)
		candidate.SetPeriodRange(2, 1, 3) // Same time as L01
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing1, existing2}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		excludeClass := int32(1001)
		policy.ExcludeClassID = &excludeClass // Exclude old class
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "Should not conflict when excluding the old class")
	})

	t.Run("Complex schedule with multiple classes", func(t *testing.T) {
		// Student's current schedule:
		// - Monday: 1-3 (CO2003), 7-9 (CO2004)
		// - Tuesday: 4-6 (CO3001)
		// - Thursday: 1-3 (CO3002)
		
		existing := []*ScheduleBitset{
			func() *ScheduleBitset {
				b := NewScheduleBitset(1001)
				b.SetPeriodRange(2, 1, 3) // Monday 1-3
				b.SetWeeksMask(0xFFFF << 34)
				return b
			}(),
			func() *ScheduleBitset {
				b := NewScheduleBitset(1002)
				b.SetPeriodRange(2, 7, 9) // Monday 7-9
				b.SetWeeksMask(0xFFFF << 34)
				return b
			}(),
			func() *ScheduleBitset {
				b := NewScheduleBitset(2001)
				b.SetPeriodRange(3, 4, 6) // Tuesday 4-6
				b.SetWeeksMask(0xFFFF << 34)
				return b
			}(),
			func() *ScheduleBitset {
				b := NewScheduleBitset(3001)
				b.SetPeriodRange(5, 1, 3) // Thursday 1-3
				b.SetWeeksMask(0xFFFF << 34)
				return b
			}(),
		}
		
		t.Run("Add Friday class - no conflict", func(t *testing.T) {
			candidate := NewScheduleBitset(4001)
			candidate.SetPeriodRange(6, 4, 6) // Friday 4-6
			candidate.SetWeeksMask(0xFFFF << 34)
			
			policy := NewScheduleConflictPolicy()
			policy.ExistingSchedules = existing
			policy.CandidateSchedules = []*ScheduleBitset{candidate}
			
			hasConflict := policy.HasConflict()
			assert.False(t, hasConflict)
		})
		
		t.Run("Add Monday 2-4 - CONFLICT with CO2003", func(t *testing.T) {
			candidate := NewScheduleBitset(4002)
			candidate.SetPeriodRange(2, 2, 4) // Monday 2-4 - overlaps 2,3
			candidate.SetWeeksMask(0xFFFF << 34)
			
			policy := NewScheduleConflictPolicy()
			policy.ExistingSchedules = existing
			policy.CandidateSchedules = []*ScheduleBitset{candidate}
			
			hasConflict := policy.HasConflict()
			assert.True(t, hasConflict)
			
			detail := policy.GetConflictDetail()
			require.NotNil(t, detail)
			assert.Equal(t, int32(1001), detail.ConflictClassID)
		})
		
		t.Run("Add Monday 4-6 - no conflict (gap between classes)", func(t *testing.T) {
			candidate := NewScheduleBitset(4003)
			candidate.SetPeriodRange(2, 4, 6) // Monday 4-6 - between 1-3 and 7-9
			candidate.SetWeeksMask(0xFFFF << 34)
			
			policy := NewScheduleConflictPolicy()
			policy.ExistingSchedules = existing
			policy.CandidateSchedules = []*ScheduleBitset{candidate}
			
			hasConflict := policy.HasConflict()
			assert.False(t, hasConflict)
		})
	})
}

// ============================================================================
// Performance Tests for Large Schedule Sets
// ============================================================================

func TestConflictService_Performance(t *testing.T) {
	t.Run("Check against 20 existing classes", func(t *testing.T) {
		// Simulate student with 20 registered classes (unrealistic but stress test)
		existing := make([]*ScheduleBitset, 20)
		for i := 0; i < 20; i++ {
			b := NewScheduleBitset(int32(i + 1))
			// Spread across different days and periods
			day := 2 + (i % 7)       // Days 2-8
			period := 1 + (i % 12)   // Periods 1-12
			b.SetSlot(day, period)
			b.SetWeeksMask(0xFFFF << 34)
			existing[i] = b
		}
		
		// Try to add a new class
		candidate := NewScheduleBitset(9999)
		candidate.SetSlot(2, 1) // Monday period 1 - conflicts with first class
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = existing
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.True(t, hasConflict)
		
		detail := policy.GetConflictDetail()
		assert.NotNil(t, detail)
		assert.Equal(t, int32(1), detail.ConflictClassID)
	})
}

// ============================================================================
// Edge Cases
// ============================================================================

func TestConflictService_EdgeCases(t *testing.T) {
	t.Run("Empty candidate list", func(t *testing.T) {
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{}
		
		hasConflict := policy.HasConflict()
		detail := policy.GetConflictDetail()
		assert.False(t, hasConflict)
		assert.Nil(t, detail)
	})

	t.Run("Empty existing list", func(t *testing.T) {
		candidate := NewScheduleBitset(1001)
		candidate.SetPeriodRange(2, 1, 3)
		candidate.SetWeeksMask(0xFFFF << 34)
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		detail := policy.GetConflictDetail()
		assert.False(t, hasConflict)
		assert.Nil(t, detail)
	})

	t.Run("Both empty", func(t *testing.T) {
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{}
		policy.CandidateSchedules = []*ScheduleBitset{}
		
		hasConflict := policy.HasConflict()
		detail := policy.GetConflictDetail()
		assert.False(t, hasConflict)
		assert.Nil(t, detail)
	})

	t.Run("Candidate with no weeks set", func(t *testing.T) {
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFFFF << 34)
		
		candidate := NewScheduleBitset(2001)
		candidate.SetPeriodRange(2, 1, 3) // Same time slot
		// No weeks set - WeeksMask = 0
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "No weeks overlap means no conflict")
	})

	t.Run("Candidate with no periods set", func(t *testing.T) {
		existing := NewScheduleBitset(1001)
		existing.SetPeriodRange(2, 1, 3)
		existing.SetWeeksMask(0xFFFF << 34)
		
		candidate := NewScheduleBitset(2001)
		// No periods set
		candidate.SetWeeksMask(0xFFFF << 34) // Same weeks
		
		policy := NewScheduleConflictPolicy()
		policy.ExistingSchedules = []*ScheduleBitset{existing}
		policy.CandidateSchedules = []*ScheduleBitset{candidate}
		
		hasConflict := policy.HasConflict()
		assert.False(t, hasConflict, "No day/period overlap means no conflict")
	})
}

// ============================================================================
// ConflictCheckRequest Tests
// ============================================================================

func TestConflictCheckRequest_Validation(t *testing.T) {
	t.Run("Valid request", func(t *testing.T) {
		req := ConflictCheckRequest{
			CandidateClassIDs: []int32{100},
			ExistingClassIDs:  []int32{1, 2, 3},
		}
		assert.NotEmpty(t, req.CandidateClassIDs)
		assert.NotEmpty(t, req.ExistingClassIDs)
	})

	t.Run("Empty candidates", func(t *testing.T) {
		req := ConflictCheckRequest{
			CandidateClassIDs: []int32{},
			ExistingClassIDs:  []int32{1, 2, 3},
		}
		assert.Empty(t, req.CandidateClassIDs)
	})

	t.Run("Empty existing", func(t *testing.T) {
		req := ConflictCheckRequest{
			CandidateClassIDs: []int32{100},
			ExistingClassIDs:  []int32{},
		}
		assert.Empty(t, req.ExistingClassIDs)
	})

	t.Run("With exclude class for change operation", func(t *testing.T) {
		req := ConflictCheckRequest{
			CandidateClassIDs:   []int32{100},
			ExistingClassIDs:    []int32{50, 60, 70},
			ClassIDBeingChanged: 50, // Exclude class 50 during change operation
		}
		assert.Equal(t, int32(50), req.ClassIDBeingChanged)
	})
}
