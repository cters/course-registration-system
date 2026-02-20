package schedule

// ConflictDetail provides information about a detected conflict
type ConflictDetail struct {
	CandidateClassID  int32 // Class attempting to register
	ConflictClassID   int32 // Existing class that conflicts
	DayOfWeek         int32 // Day where conflict occurs
	CandidatePeriods  [2]int32 // [start, end] periods of candidate
	ConflictPeriods   [2]int32 // [start, end] periods of existing
	OverlappingWeeks  []int32 // List of overlapping week numbers (for debugging)
}

// ScheduleConflictPolicy encapsulates schedule conflict detection logic
type ScheduleConflictPolicy struct {
	ExistingSchedules []*ScheduleBitset
	CandidateSchedules []*ScheduleBitset
	ExcludeClassID *int32
}

// NewScheduleConflictPolicy creates a new conflict policy
func NewScheduleConflictPolicy() *ScheduleConflictPolicy {
	return &ScheduleConflictPolicy{
		ExistingSchedules:  make([]*ScheduleBitset, 0),
		CandidateSchedules: make([]*ScheduleBitset, 0),
	}
}

func (p *ScheduleConflictPolicy) WithExistingSchedules(schedules []*ScheduleBitset) *ScheduleConflictPolicy {
	p.ExistingSchedules = schedules
	return p
}

func (p *ScheduleConflictPolicy) WithCandidateSchedules(schedules []*ScheduleBitset) *ScheduleConflictPolicy {
	p.CandidateSchedules = schedules
	return p
}

// WithExcludeClassID sets the class ID to exclude (for change class scenario)
func (p *ScheduleConflictPolicy) WithExcludeClassID(classID int32) *ScheduleConflictPolicy {
	p.ExcludeClassID = &classID
	return p
}

func (p *ScheduleConflictPolicy) HasConflict() bool {
	// Edge case: candidate has no schedules → auto pass
	if len(p.CandidateSchedules) == 0 {
		return false
	}
	if p.allCandidatesEmpty() {
		return false
	}

	// Edge case: no existing schedules → no conflict possible
	if len(p.ExistingSchedules) == 0 {
		return false
	}

	// Check each candidate against all existing schedules
	for _, candidate := range p.CandidateSchedules {
		for _, existing := range p.ExistingSchedules {
			// Skip if this is the excluded class (change class scenario)
			if p.ExcludeClassID != nil && existing.ClassID == *p.ExcludeClassID {
				continue
			}

			if candidate.HasConflict(existing) {
				return true
			}
		}
	}

	return false
}

func (p *ScheduleConflictPolicy) GetConflictDetail() *ConflictDetail {
	if len(p.CandidateSchedules) == 0 || p.allCandidatesEmpty() {
		return nil
	}

	for _, candidate := range p.CandidateSchedules {
		for _, existing := range p.ExistingSchedules {
			// Skip excluded class
			if p.ExcludeClassID != nil && existing.ClassID == *p.ExcludeClassID {
				continue
			}

			if candidate.HasConflict(existing) {
				return &ConflictDetail{
					CandidateClassID: candidate.ClassID,
					ConflictClassID:  existing.ClassID,
				}
			}
		}
	}

	return nil
}

// allCandidatesEmpty checks if all candidate bitsets are empty
func (p *ScheduleConflictPolicy) allCandidatesEmpty() bool {
	for _, candidate := range p.CandidateSchedules {
		if !candidate.IsEmpty() {
			return false
		}
	}
	return true
}


// MergeExistingSchedules creates a single merged bitset from existing schedules
// This is useful when you want to check against a combined schedule mask
func MergeExistingSchedules(schedules []*ScheduleBitset, excludeClassID *int32) *ScheduleBitset {
	result := NewScheduleBitset(0)

	for _, s := range schedules {
		if excludeClassID != nil && s.ClassID == *excludeClassID {
			continue
		}
		result.Merge(s)
	}

	return result
}
