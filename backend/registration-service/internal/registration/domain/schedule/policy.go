package schedule

// ============================================================================
// Schedule Conflict Policy - Pure Domain Logic
// ============================================================================
//
// DESIGN PRINCIPLES:
// 1. Pure function - no I/O, no side effects
// 2. All data must be provided upfront (loaded from gRPC/cache)
// 3. Clear separation from data access layer
// 4. Supports both new registration and class change scenarios
//
// CONFLICT DEFINITION:
// Two schedules conflict if:
// - Same day AND overlapping periods AND overlapping weeks
//
// This is implemented using bitwise operations for O(1) conflict detection.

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
// This is the core domain policy for schedule conflicts.
type ScheduleConflictPolicy struct {
	// ExistingSchedules are schedules of classes the student is already registered for
	ExistingSchedules []*ScheduleBitset

	// CandidateSchedules are schedules of the class the student wants to register
	CandidateSchedules []*ScheduleBitset

	// ExcludeClassID is used for "change class" scenario
	// Schedules from this class will be ignored when checking conflicts
	ExcludeClassID *int32
}

// NewScheduleConflictPolicy creates a new conflict policy
func NewScheduleConflictPolicy() *ScheduleConflictPolicy {
	return &ScheduleConflictPolicy{
		ExistingSchedules:  make([]*ScheduleBitset, 0),
		CandidateSchedules: make([]*ScheduleBitset, 0),
	}
}

// WithExistingSchedules sets the existing schedules
func (p *ScheduleConflictPolicy) WithExistingSchedules(schedules []*ScheduleBitset) *ScheduleConflictPolicy {
	p.ExistingSchedules = schedules
	return p
}

// WithCandidateSchedules sets the candidate schedules
func (p *ScheduleConflictPolicy) WithCandidateSchedules(schedules []*ScheduleBitset) *ScheduleConflictPolicy {
	p.CandidateSchedules = schedules
	return p
}

// WithExcludeClassID sets the class ID to exclude (for change class scenario)
func (p *ScheduleConflictPolicy) WithExcludeClassID(classID int32) *ScheduleConflictPolicy {
	p.ExcludeClassID = &classID
	return p
}

// HasConflict checks if there is any schedule conflict
// Returns true if conflict exists, false otherwise
//
// RULE: If candidate class has no schedule → AUTO PASS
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

// GetConflictDetail returns details about the first conflict found
// Returns nil if no conflict exists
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
					// Note: Detailed period info would require keeping original schedule data
					// For now we just return class IDs which is sufficient for error message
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

// ============================================================================
// Convenience Functions
// ============================================================================

// CheckScheduleConflict is a convenience function for simple conflict checking
//
// Parameters:
// - candidateSchedules: schedules of the class to register
// - existingSchedules: schedules of classes already registered
// - excludeClassID: optional class ID to exclude (for change class scenario)
//
// Returns:
// - bool: true if registration is allowed (no conflict)
// - *ConflictDetail: conflict details if any
func CheckScheduleConflict(
	candidateSchedules []*ScheduleBitset,
	existingSchedules []*ScheduleBitset,
	excludeClassID *int32,
) (bool, *ConflictDetail) {
	policy := NewScheduleConflictPolicy().
		WithCandidateSchedules(candidateSchedules).
		WithExistingSchedules(existingSchedules)

	if excludeClassID != nil {
		policy.WithExcludeClassID(*excludeClassID)
	}

	if policy.HasConflict() {
		return false, policy.GetConflictDetail()
	}

	return true, nil
}

// CheckScheduleConflictFromSchedules is a higher-level function that accepts
// raw Schedule structs instead of bitsets
//
// Parameters:
// - candidateClassID: the class being registered
// - allSchedules: all schedules (both candidate and existing)
// - existingClassIDs: IDs of classes already registered
// - excludeClassID: optional class ID to exclude
func CheckScheduleConflictFromSchedules(
	candidateClassID int32,
	allSchedules []Schedule,
	existingClassIDs []int32,
	excludeClassID *int32,
) (bool, *ConflictDetail) {
	// Group schedules by class
	byClass := GroupSchedulesByClass(allSchedules)

	// Get candidate bitset
	candidateBitset := byClass[candidateClassID]
	if candidateBitset == nil || candidateBitset.IsEmpty() {
		// No schedule for candidate class → auto pass
		return true, nil
	}

	// Build list of existing bitsets
	var existingBitsets []*ScheduleBitset
	for _, classID := range existingClassIDs {
		if bitset, ok := byClass[classID]; ok {
			existingBitsets = append(existingBitsets, bitset)
		}
	}

	// Check conflict
	return CheckScheduleConflict(
		[]*ScheduleBitset{candidateBitset},
		existingBitsets,
		excludeClassID,
	)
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
