package cache

import (
	"math/rand"
	"time"
)

const (
	CouresDetailTTL  = 10 * time.Minute
	SubjectFactTTL   = 48 * time.Hour
	CourseListTTL    = 3 * time.Minute
	SubjectSearchTTL = 30 * time.Second
	ClassDetailTTL   = 5 * time.Minute
	ClassListTTL     = 3 * time.Minute
	ScheduleListTTL  = 5 * time.Minute

	// GetClassById
	ClassSummaryTTL = 30 * time.Minute

	// GetClassDetails
	ClassDetailsTTL = 5 * time.Minute

	// GetClassesByCourseID
	ClassesListTTL = 10 * time.Minute

	// ✅ Enrollment counts: shorter TTL since it changes frequently
	EnrollmentCountsTTL = 30 * time.Second

	// Negative caching: NOT_FOUND sentinel to prevent repeated DB queries
	NotFoundTTL = 1 * time.Minute

	// ============================================================================
	// ENROLLMENT FACTS CACHE TTLs
	// ============================================================================

	// ClassFact: class capacity, subject info - rarely changes during registration
	ClassFactTTL = 1 * time.Hour

	// SubjectPrerequisiteMasks: curriculum data is static (prerequisite relationships)
	SubjectPrereqMaskTTL = 24 * time.Hour

	// StudentPassedSubjectsMask: changes only after grades finalized
	// Shorter TTL to pick up grade changes within same day
	StudentPassedMaskTTL = 5 * time.Minute
)

func AddJitter(baseTTL time.Duration) time.Duration {
	if baseTTL <= 0 {
		return baseTTL
	}
	// Add up to 10% jitter
	jitterMax := int64(baseTTL) / 10
	if jitterMax == 0 {
		return baseTTL
	}
	jitter := rand.Int63n(jitterMax)
	return baseTTL + time.Duration(jitter)
}
