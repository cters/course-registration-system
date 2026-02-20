package schedule

// ============================================================================
// Schedule Bitset - High-Performance Time Slot Encoding
// ============================================================================
//
// DESIGN RATIONALE:
// A schedule conflict exists when two classes occupy the same time slot.
// By encoding schedules as bitmasks, we can detect conflicts with O(1) bitwise AND.
//
// ENCODING SCHEME:
// A schedule is encoded into a 3-dimensional bitmask:
// - Day of Week: 7 days (Monday=2 to Sunday=8, mapped to 0-6)
// - Period: 12 periods per day (1-12, mapped to 0-11)
// - Week: 52 weeks per year (1-52, mapped to 0-51)
//
// TOTAL BITS NEEDED:
// 7 days × 12 periods = 84 time slots per week
// 84 slots × 52 weeks = 4,368 bits total
// We use []uint64 to store this (69 uint64 words = 4,416 bits)
//
// SIMPLIFIED APPROACH (for most use cases):
// If weeks don't overlap, we can use a simpler 2D encoding:
// 7 days × 12 periods = 84 bits (fits in 2 uint64)
// Plus separate weeks_mask (uint64) for week overlap check.

// ScheduleBitset represents encoded schedule slots for conflict detection
// Uses a hybrid approach:
// - DayPeriodMask: 84 bits for day×period combinations
// - WeeksMask: 64 bits for week numbers (supports weeks 1-64)
type ScheduleBitset struct {
	// DayPeriodMask encodes occupied day+period slots
	// Bit layout: day * 12 + (period - 1)
	// Uses 2 uint64 words to store 84 bits (7 days × 12 periods)
	DayPeriodMask [2]uint64

	// WeeksMask encodes which weeks this schedule applies to
	// Bit (week-1) = 1 if schedule is active in that week
	WeeksMask uint64

	// ClassID for debugging and cache key purposes
	ClassID int32
}

// NewScheduleBitset creates an empty schedule bitset
func NewScheduleBitset(classID int32) *ScheduleBitset {
	return &ScheduleBitset{
		ClassID: classID,
	}
}

// SetSlot marks a time slot as occupied
// dayOfWeek: 2 (Monday) to 8 (Sunday)
// period: 1 to 12
func (b *ScheduleBitset) SetSlot(dayOfWeek, period int) {
	if dayOfWeek < 2 || dayOfWeek > 8 {
		return // Invalid day
	}
	if period < 1 || period > 12 {
		return // Invalid period
	}

	// Map day 2-8 to index 0-6
	dayIndex := dayOfWeek - 2
	// Map period 1-12 to index 0-11
	periodIndex := period - 1

	// Calculate bit position: day * 12 + period
	bitPos := dayIndex*12 + periodIndex

	// Set bit in appropriate word
	if bitPos < 64 {
		b.DayPeriodMask[0] |= 1 << bitPos
	} else {
		b.DayPeriodMask[1] |= 1 << (bitPos - 64)
	}
}

// SetPeriodRange marks a range of periods as occupied
// dayOfWeek: 2-8, periodStart/periodEnd: 1-12
func (b *ScheduleBitset) SetPeriodRange(dayOfWeek, periodStart, periodEnd int) {
	for p := periodStart; p <= periodEnd; p++ {
		b.SetSlot(dayOfWeek, p)
	}
}

// SetWeek marks a week as active
// week: 1-64 (typically 1-52 for academic year)
func (b *ScheduleBitset) SetWeek(week int) {
	if week < 1 || week > 64 {
		return
	}
	b.WeeksMask |= 1 << (week - 1)
}

// SetWeeksMask sets the weeks mask directly from a bitmask
// This is more efficient than parsing a string when the bitmask is already available
func (b *ScheduleBitset) SetWeeksMask(mask uint64) {
	b.WeeksMask = mask
}

// SetWeeksFromString parses weeks string and sets bits
// Supports formats: "35|36|37" or "35,36,37"
func (b *ScheduleBitset) SetWeeksFromString(weeksStr string) {
	if weeksStr == "" {
		return
	}

	// Detect delimiter
	delimiter := byte('|')
	for i := 0; i < len(weeksStr); i++ {
		if weeksStr[i] == ',' {
			delimiter = ','
			break
		}
	}

	// Parse weeks
	var num int
	for i := 0; i <= len(weeksStr); i++ {
		if i == len(weeksStr) || weeksStr[i] == delimiter {
			if num > 0 && num <= 64 {
				b.SetWeek(num)
			}
			num = 0
		} else if weeksStr[i] >= '0' && weeksStr[i] <= '9' {
			num = num*10 + int(weeksStr[i]-'0')
		}
	}
}

// HasSlot checks if a specific slot is occupied
func (b *ScheduleBitset) HasSlot(dayOfWeek, period int) bool {
	if dayOfWeek < 2 || dayOfWeek > 8 || period < 1 || period > 12 {
		return false
	}

	dayIndex := dayOfWeek - 2
	periodIndex := period - 1
	bitPos := dayIndex*12 + periodIndex

	if bitPos < 64 {
		return (b.DayPeriodMask[0] & (1 << bitPos)) != 0
	}
	return (b.DayPeriodMask[1] & (1 << (bitPos - 64))) != 0
}

// IsEmpty returns true if no slots are set
func (b *ScheduleBitset) IsEmpty() bool {
	return b.DayPeriodMask[0] == 0 && b.DayPeriodMask[1] == 0
}

// HasWeeksOverlap checks if two bitsets have overlapping weeks
func (b *ScheduleBitset) HasWeeksOverlap(other *ScheduleBitset) bool {
	return (b.WeeksMask & other.WeeksMask) != 0
}

// HasDayPeriodOverlap checks if two bitsets have overlapping day+period slots
func (b *ScheduleBitset) HasDayPeriodOverlap(other *ScheduleBitset) bool {
	return (b.DayPeriodMask[0]&other.DayPeriodMask[0]) != 0 ||
		(b.DayPeriodMask[1]&other.DayPeriodMask[1]) != 0
}

// HasConflict returns true if this bitset conflicts with another
// Conflict = same day+period slots AND overlapping weeks
func (b *ScheduleBitset) HasConflict(other *ScheduleBitset) bool {
	// Must have overlapping day+period AND overlapping weeks
	if !b.HasDayPeriodOverlap(other) {
		return false
	}
	return b.HasWeeksOverlap(other)
}

// Merge combines another bitset into this one (OR operation)
func (b *ScheduleBitset) Merge(other *ScheduleBitset) {
	b.DayPeriodMask[0] |= other.DayPeriodMask[0]
	b.DayPeriodMask[1] |= other.DayPeriodMask[1]
	b.WeeksMask |= other.WeeksMask
}

// Clone creates a deep copy of this bitset
func (b *ScheduleBitset) Clone() *ScheduleBitset {
	return &ScheduleBitset{
		DayPeriodMask: b.DayPeriodMask,
		WeeksMask:     b.WeeksMask,
		ClassID:       b.ClassID,
	}
}

// ============================================================================
// Schedule Data Transfer Object
// ============================================================================

// // Schedule represents a single schedule entry from Course Service
// type Schedule struct {
// 	ScheduleID  int32
// 	ClassID     int32
// 	DayOfWeek   int32 // 2=Monday to 8=Sunday
// 	PeriodStart int32 // 1-12
// 	PeriodEnd   int32 // 1-12
// 	Weeks       string // "35|36|37|..." or "35,36,37,..."
// }

// // ToBitset converts a Schedule to a ScheduleBitset
// func (s *Schedule) ToBitset() *ScheduleBitset {
// 	bitset := NewScheduleBitset(s.ClassID)
// 	bitset.SetPeriodRange(int(s.DayOfWeek), int(s.PeriodStart), int(s.PeriodEnd))
// 	bitset.SetWeeksFromString(s.Weeks)
// 	return bitset
// }

// // SchedulesToBitset converts multiple schedules into a single merged bitset
// func SchedulesToBitset(schedules []Schedule, classID int32) *ScheduleBitset {
// 	result := NewScheduleBitset(classID)
// 	for _, s := range schedules {
// 		if s.ClassID == classID {
// 			bitset := s.ToBitset()
// 			result.Merge(bitset)
// 		}
// 	}
// 	return result
// }

// // GroupSchedulesByClass groups schedules by class ID and returns map of bitsets
// func GroupSchedulesByClass(schedules []Schedule) map[int32]*ScheduleBitset {
// 	result := make(map[int32]*ScheduleBitset)

// 	for _, s := range schedules {
// 		bitset, exists := result[s.ClassID]
// 		if !exists {
// 			bitset = NewScheduleBitset(s.ClassID)
// 			result[s.ClassID] = bitset
// 		}
// 		bitset.SetPeriodRange(int(s.DayOfWeek), int(s.PeriodStart), int(s.PeriodEnd))
// 		bitset.SetWeeksFromString(s.Weeks)
// 	}

// 	return result
// }
