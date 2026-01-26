package schedule

import (
	"testing"
)

// ============================================================================
// ScheduleBitset Tests
// ============================================================================

func TestScheduleBitset_SetSlot(t *testing.T) {
	tests := []struct {
		name      string
		dayOfWeek int
		period    int
		wantSet   bool // whether the slot should be set
	}{
		{
			name:      "Monday period 1",
			dayOfWeek: 2, // Monday
			period:    1,
			wantSet:   true,
		},
		{
			name:      "Friday period 10",
			dayOfWeek: 6, // Friday
			period:    10,
			wantSet:   true,
		},
		{
			name:      "Sunday period 12",
			dayOfWeek: 8, // Sunday
			period:    12,
			wantSet:   true,
		},
		{
			name:      "Invalid day (1) - should not set",
			dayOfWeek: 1, // Invalid
			period:    1,
			wantSet:   false,
		},
		{
			name:      "Invalid period (0) - should not set",
			dayOfWeek: 2,
			period:    0, // Invalid
			wantSet:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bitset := NewScheduleBitset(1)
			bitset.SetSlot(tt.dayOfWeek, tt.period)

			hasSlot := bitset.HasSlot(tt.dayOfWeek, tt.period)
			if hasSlot != tt.wantSet {
				t.Errorf("SetSlot() then HasSlot() = %v, want %v", hasSlot, tt.wantSet)
			}
		})
	}
}

func TestScheduleBitset_SetPeriodRange(t *testing.T) {
	bitset := NewScheduleBitset(1)
	bitset.SetPeriodRange(2, 1, 4) // Monday, periods 1-4

	// Check all periods in range are set
	for p := 1; p <= 4; p++ {
		if !bitset.HasSlot(2, p) {
			t.Errorf("SetPeriodRange() should set period %d", p)
		}
	}

	// Check period outside range is not set
	if bitset.HasSlot(2, 5) {
		t.Error("SetPeriodRange() should not set period 5")
	}
}

func TestScheduleBitset_HasConflict(t *testing.T) {
	tests := []struct {
		name         string
		slot1Day     int
		slot1Start   int
		slot1End     int
		slot1Weeks   string
		slot2Day     int
		slot2Start   int
		slot2End     int
		slot2Weeks   string
		wantConflict bool
	}{
		{
			name:         "Same day, overlapping periods, same weeks - should conflict",
			slot1Day:     2, // Monday
			slot1Start:   1,
			slot1End:     4,
			slot1Weeks:   "1|2|3|4|5",
			slot2Day:     2, // Monday
			slot2Start:   3, // Overlaps with slot1
			slot2End:     6,
			slot2Weeks:   "1|2|3|4|5",
			wantConflict: true,
		},
		{
			name:         "Same day, non-overlapping periods - no conflict",
			slot1Day:     2, // Monday
			slot1Start:   1,
			slot1End:     3,
			slot1Weeks:   "1|2|3|4|5",
			slot2Day:     2, // Monday
			slot2Start:   4, // Starts after slot1 ends
			slot2End:     6,
			slot2Weeks:   "1|2|3|4|5",
			wantConflict: false,
		},
		{
			name:         "Different days - no conflict",
			slot1Day:     2, // Monday
			slot1Start:   1,
			slot1End:     4,
			slot1Weeks:   "1|2|3|4|5",
			slot2Day:     3, // Tuesday
			slot2Start:   1, // Same periods
			slot2End:     4,
			slot2Weeks:   "1|2|3|4|5",
			wantConflict: false,
		},
		{
			name:         "Same day/periods, different weeks - no conflict",
			slot1Day:     2,
			slot1Start:   1,
			slot1End:     4,
			slot1Weeks:   "1|2|3|4", // Weeks 1-4
			slot2Day:     2,
			slot2Start:   1,
			slot2End:     4,
			slot2Weeks:   "5|6|7|8", // Weeks 5-8
			wantConflict: false,
		},
		{
			name:         "Same day/periods, overlapping weeks - should conflict",
			slot1Day:     2,
			slot1Start:   1,
			slot1End:     4,
			slot1Weeks:   "1|2|3|4|5", // Weeks 1-5
			slot2Day:     2,
			slot2Start:   1,
			slot2End:     4,
			slot2Weeks:   "4|5|6|7|8", // Weeks 4-8 (overlaps 4-5)
			wantConflict: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bitset1 := NewScheduleBitset(1)
			bitset1.SetPeriodRange(tt.slot1Day, tt.slot1Start, tt.slot1End)
			bitset1.SetWeeksFromString(tt.slot1Weeks)

			bitset2 := NewScheduleBitset(2)
			bitset2.SetPeriodRange(tt.slot2Day, tt.slot2Start, tt.slot2End)
			bitset2.SetWeeksFromString(tt.slot2Weeks)

			got := bitset1.HasConflict(bitset2)
			if got != tt.wantConflict {
				t.Errorf("HasConflict() = %v, want %v", got, tt.wantConflict)
			}

			// Conflict should be symmetric
			got2 := bitset2.HasConflict(bitset1)
			if got2 != tt.wantConflict {
				t.Errorf("HasConflict() symmetric = %v, want %v", got2, tt.wantConflict)
			}
		})
	}
}

func TestScheduleBitset_Empty(t *testing.T) {
	empty1 := NewScheduleBitset(1)
	empty2 := NewScheduleBitset(2)

	// Empty bitsets should not conflict
	if empty1.HasConflict(empty2) {
		t.Error("Empty bitsets should not conflict")
	}

	// Empty check
	if !empty1.IsEmpty() {
		t.Error("New bitset should be empty")
	}

	// After setting a slot, should not be empty
	empty1.SetSlot(2, 1)
	if empty1.IsEmpty() {
		t.Error("Bitset with slot should not be empty")
	}
}

// ============================================================================
// ScheduleConflictPolicy Tests
// ============================================================================

func TestScheduleConflictPolicy_HasConflict(t *testing.T) {
	tests := []struct {
		name           string
		existingSlots  []struct{ day, start, end int; weeks string }
		candidateSlots []struct{ day, start, end int; weeks string }
		wantConflict   bool
	}{
		{
			name:           "No existing, no candidate - no conflict",
			existingSlots:  nil,
			candidateSlots: nil,
			wantConflict:   false,
		},
		{
			name: "Existing only - no conflict",
			existingSlots: []struct{ day, start, end int; weeks string }{
				{2, 1, 3, "1|2|3|4|5"},
			},
			candidateSlots: nil,
			wantConflict:   false,
		},
		{
			name: "Candidate overlaps existing - conflict",
			existingSlots: []struct{ day, start, end int; weeks string }{
				{2, 1, 3, "1|2|3|4|5"},
			},
			candidateSlots: []struct{ day, start, end int; weeks string }{
				{2, 2, 4, "1|2|3|4|5"},
			},
			wantConflict: true,
		},
		{
			name: "Candidate does not overlap existing - no conflict",
			existingSlots: []struct{ day, start, end int; weeks string }{
				{2, 1, 3, "1|2|3|4|5"},
			},
			candidateSlots: []struct{ day, start, end int; weeks string }{
				{2, 4, 6, "1|2|3|4|5"},
			},
			wantConflict: false,
		},
		{
			name: "Multiple candidates, one conflicts - conflict",
			existingSlots: []struct{ day, start, end int; weeks string }{
				{2, 1, 3, "1|2|3|4|5"},
			},
			candidateSlots: []struct{ day, start, end int; weeks string }{
				{3, 1, 3, "1|2|3|4|5"}, // Different day - no conflict
				{2, 2, 4, "1|2|3|4|5"}, // Overlaps!
			},
			wantConflict: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var existingBitsets []*ScheduleBitset
			for i, slot := range tt.existingSlots {
				bitset := NewScheduleBitset(int32(i + 1))
				bitset.SetPeriodRange(slot.day, slot.start, slot.end)
				bitset.SetWeeksFromString(slot.weeks)
				existingBitsets = append(existingBitsets, bitset)
			}

			var candidateBitsets []*ScheduleBitset
			for i, slot := range tt.candidateSlots {
				bitset := NewScheduleBitset(int32(i + 100))
				bitset.SetPeriodRange(slot.day, slot.start, slot.end)
				bitset.SetWeeksFromString(slot.weeks)
				candidateBitsets = append(candidateBitsets, bitset)
			}

			policy := NewScheduleConflictPolicy().
				WithExistingSchedules(existingBitsets).
				WithCandidateSchedules(candidateBitsets)

			got := policy.HasConflict()
			if got != tt.wantConflict {
				t.Errorf("HasConflict() = %v, want %v", got, tt.wantConflict)
			}
		})
	}
}

func TestScheduleConflictPolicy_GetConflictDetail(t *testing.T) {
	// Add existing schedule: Monday 1-3
	existing := NewScheduleBitset(1)
	existing.SetPeriodRange(2, 1, 3)
	existing.SetWeeksFromString("1|2|3|4|5")

	// Add candidate that overlaps: Monday 2-4
	candidate := NewScheduleBitset(2)
	candidate.SetPeriodRange(2, 2, 4)
	candidate.SetWeeksFromString("1|2|3|4|5")

	policy := NewScheduleConflictPolicy().
		WithExistingSchedules([]*ScheduleBitset{existing}).
		WithCandidateSchedules([]*ScheduleBitset{candidate})

	detail := policy.GetConflictDetail()
	if detail == nil {
		t.Fatal("GetConflictDetail() should return conflict detail")
	}

	// Should return class IDs
	if detail.CandidateClassID == 0 || detail.ConflictClassID == 0 {
		t.Error("GetConflictDetail() should set class IDs")
	}
}

func TestScheduleConflictPolicy_WithExcludeClassID(t *testing.T) {
	// Existing schedule
	existing := NewScheduleBitset(1)
	existing.SetPeriodRange(2, 1, 3)
	existing.SetWeeksFromString("1|2|3|4|5")

	// Candidate that overlaps
	candidate := NewScheduleBitset(2)
	candidate.SetPeriodRange(2, 2, 4)
	candidate.SetWeeksFromString("1|2|3|4|5")

	// Without exclude - should conflict
	policy1 := NewScheduleConflictPolicy().
		WithExistingSchedules([]*ScheduleBitset{existing}).
		WithCandidateSchedules([]*ScheduleBitset{candidate})

	if !policy1.HasConflict() {
		t.Error("Should have conflict without exclude")
	}

	// With exclude (excluding the existing) - should not conflict
	policy2 := NewScheduleConflictPolicy().
		WithExistingSchedules([]*ScheduleBitset{existing}).
		WithCandidateSchedules([]*ScheduleBitset{candidate}).
		WithExcludeClassID(1)

	if policy2.HasConflict() {
		t.Error("Should not have conflict when existing is excluded")
	}
}

// ============================================================================
// SetWeeksFromString Tests
// ============================================================================

func TestSetWeeksFromString(t *testing.T) {
	tests := []struct {
		name  string
		weeks string
		check []int // weeks that should be set
	}{
		{
			name:  "Single week",
			weeks: "1",
			check: []int{1},
		},
		{
			name:  "Pipe separated",
			weeks: "1|2|3",
			check: []int{1, 2, 3},
		},
		{
			name:  "Comma separated",
			weeks: "1,2,3",
			check: []int{1, 2, 3},
		},
		{
			name:  "Week 52",
			weeks: "52",
			check: []int{52},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bitset := NewScheduleBitset(1)
			bitset.SetWeeksFromString(tt.weeks)

			for _, week := range tt.check {
				expected := uint64(1) << (week - 1)
				if (bitset.WeeksMask & expected) == 0 {
					t.Errorf("SetWeeksFromString(%q) should set week %d", tt.weeks, week)
				}
			}
		})
	}
}

// ============================================================================
// Benchmarks
// ============================================================================

func BenchmarkScheduleBitset_SetPeriodRange(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bitset := NewScheduleBitset(1)
		bitset.SetPeriodRange(3, 1, 4)
		bitset.SetWeeksFromString("1|2|3|4|5")
	}
}

func BenchmarkScheduleBitset_HasConflict(b *testing.B) {
	bitset1 := NewScheduleBitset(1)
	bitset1.SetPeriodRange(2, 1, 4)
	bitset1.SetWeeksFromString("1|2|3|4|5")

	bitset2 := NewScheduleBitset(2)
	bitset2.SetPeriodRange(2, 3, 6)
	bitset2.SetWeeksFromString("1|2|3|4|5")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bitset1.HasConflict(bitset2)
	}
}

func BenchmarkScheduleConflictPolicy_HasConflict_5Classes(b *testing.B) {
	// Setup: 5 existing classes, 1 candidate
	slots := []struct{ day, start, end int }{
		{2, 1, 2},
		{3, 3, 4},
		{4, 5, 6},
		{5, 7, 8},
		{6, 9, 10},
	}

	existingBitsets := make([]*ScheduleBitset, len(slots))
	for i, slot := range slots {
		existingBitsets[i] = NewScheduleBitset(int32(i + 1))
		existingBitsets[i].SetPeriodRange(slot.day, slot.start, slot.end)
		existingBitsets[i].SetWeeksFromString("1|2|3|4|5")
	}

	candidate := NewScheduleBitset(100)
	candidate.SetPeriodRange(7, 1, 4)
	candidate.SetWeeksFromString("1|2|3|4|5")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		policy := NewScheduleConflictPolicy().
			WithExistingSchedules(existingBitsets).
			WithCandidateSchedules([]*ScheduleBitset{candidate})
		_ = policy.HasConflict()
	}
}
