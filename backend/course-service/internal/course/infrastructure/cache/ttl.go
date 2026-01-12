package cache

import "time"

const (
	CouresDetailTTL   = 10 * time.Minute
	CourseListTTL     = 3 * time.Minute
	SubjectSearchTTL  = 30 * time.Second
	ClassDetailTTL    = 5 * time.Minute
	ClassListTTL      = 3 * time.Minute
	ScheduleListTTL   = 5 * time.Minute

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
)