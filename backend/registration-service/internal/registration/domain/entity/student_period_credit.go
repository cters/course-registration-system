package entity

import "time"

// StudentPeriodCredit represents the aggregate root for credit tracking
// Denormalized from individual registrations for O(1) credit validation
//
// Domain Invariant: total_credits <= max_credits (must always be true)
//
// Used in high-concurrency scenarios:
//   - Lock point for enrollment requests (pessimistic locking)
//   - Credit limit verification before accepting registration
//   - Atomic credit updates with registration changes
type StudentPeriodCredit struct {
	StudentID    string    // FK to User table (via Auth Service)
	PeriodID     int32     // FK to RegistrationPeriods
	TotalCredits int32     // Sum of all Registration.subject_credits for this student/period
	MaxCredits   int32     // Credit limit for this period (may vary by student/period)
	UpdatedAt    time.Time // Last modification timestamp
	CreatedAt    time.Time // First creation timestamp
}

// CanEnroll checks if adding credits would exceed limit
func (spc *StudentPeriodCredit) CanEnroll(additionalCredits int32) bool {
	return spc.TotalCredits+additionalCredits <= spc.MaxCredits
}

// AddCredits increases total (caller responsible for checking invariant)
func (spc *StudentPeriodCredit) AddCredits(credits int32) {
	spc.TotalCredits += credits
}

// RemoveCredits decreases total (prevents negative)
func (spc *StudentPeriodCredit) RemoveCredits(credits int32) {
	spc.TotalCredits -= credits
	if spc.TotalCredits < 0 {
		spc.TotalCredits = 0
	}
}

// IsAtLimit checks if exactly at max capacity
func (spc *StudentPeriodCredit) IsAtLimit() bool {
	return spc.TotalCredits == spc.MaxCredits
}

// GetAvailableCredits returns how many credits can still be enrolled
func (spc *StudentPeriodCredit) GetAvailableCredits() int32 {
	available := spc.MaxCredits - spc.TotalCredits
	if available < 0 {
		available = 0
	}
	return available
}
