package cache

import "time"

// ═══════════════════════════════════════════════════════════════════════════════
// CENTRALIZED TTL CONFIGURATION
// All cache TTL values in one place for easy tuning and consistency.
// ═══════════════════════════════════════════════════════════════════════════════

const (
	// ── Course / Subject ─────────────────────────────────────────────────
	CourseDetailTTL  = 10 * time.Minute // GetFullCourseInfoById
	CourseListTTL    = 3 * time.Minute  // GetCourseBySubjectIdAndTerm
	SubjectSearchTTL = 30 * time.Second // SearchSubjectsByCode

	// ── Class ────────────────────────────────────────────────────────────
	ClassFactTTL    = 1 * time.Hour    // GetClassFact (capacity, credits — stable)
	ClassSummaryTTL = 30 * time.Minute // GetClassById (lightweight + schedules)
	ClassDetailsTTL = 5 * time.Minute  // GetClassDetails (full payload)
	ClassesListTTL  = 10 * time.Minute // GetClassesByCourseID (list + schedules)

	// ── Schedule ─────────────────────────────────────────────────────────
	ScheduleListTTL    = 5 * time.Minute  // GetSchedulesByClassIDs
	ScheduleBitsetTTL  = 10 * time.Minute // ScheduleCache binary bitsets

	// ── Registration Period / Semester ────────────────────────────────────
	PeriodInfoTTL         = 24 * time.Hour // GetRegistrationPeriodById (entity)
	PeriodDTOTTL          = 24 * time.Hour // GetRegistrationPeriodById (DTO)
	PeriodListTTL         = 24 * time.Hour // GetRegistrationPeriods (all)
	PeriodFilteredTTL     = 1 * time.Hour  // GetRegistrationPeriodsFiltered (paginated)
	SemesterInfoTTL       = 24 * time.Hour // GetSemesterById

	// ── Student Registrations (enrollment snapshot) ─────────────────────
	StudentRegsTTL = 2 * time.Minute // FindByStudentIDAndPeriodID — write-through keeps data fresh without invalidation

	// ── Enrolled Set (Redis Set, Layer 1 gatekeeper) ────────────────────
	EnrolledSetTTL = 2 * time.Hour // enrolled:{student_id}:{period_id} — matches typical registration window

	// ── Slot Tracking (Lua script) ───────────────────────────────────────
	SlotTTL = 24 * time.Hour // class:remaining_slots:{classID}

	// ── Negative Cache ───────────────────────────────────────────────────
	NotFoundTTL = 1 * time.Minute // Sentinel for missing records
)