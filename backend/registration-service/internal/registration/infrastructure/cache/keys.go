package cache

import (
	"strconv"
)

const (
	// Cache key prefixes
	fullCourseInfoPrefix      = "course:full:"
	courseByIDPrefix          = "course:"
	courseBySubjectTermPrefix = "course:subject_term:"
	subjectSearchPrefix       = "subject:search:"
	classByIDPrefix           = "class:"
	classesByCoursePrefix     = "classes:course:"
	schedulesByClassIDsPrefix = "schedules:classes:"

	// New: Use-case specific prefixes with version
	classSummaryPrefix = "class:summary:"      // GetClassById: lightweight with schedules
	classDetailsPrefix = "class:details:"      // GetClassDetails: full details
	classesListPrefix  = "classes:course:list:" // GetClassesByCourseID: list with all fields

	// Student registrations per period (enrollment snapshot)
	studentRegsPrefix = "student_regs:"


	enrolledSetPrefix = "enrolled:"
	
	// Sentinel value for not found results to prevent negative caching issues
	NotFoundSentinel = "NOT_FOUND"
)

// BuildFullCourseInfoKey creates cache key for full course info without fmt.Sprintf allocation
// PERF: Allocates once with estimated capacity, avoids repeated allocations from fmt.Sprintf
func BuildFullCourseInfoKey(courseID int32) string {
	// Estimate: "course:full:" (12 bytes) + int32 max 10 digits = ~22 bytes
	b := make([]byte, 0, 22)
	b = append(b, fullCourseInfoPrefix...)
	b = strconv.AppendInt(b, int64(courseID), 10)
	return string(b)
}

// BuildCourseByIDKey creates cache key for course by ID without fmt.Sprintf allocation
// PERF: Allocates once with estimated capacity, avoids repeated allocations from fmt.Sprintf
func BuildCourseByIDKey(courseID int32) string {
	// Estimate: "course:" (7 bytes) + int32 max 10 digits = ~17 bytes
	b := make([]byte, 0, 17)
	b = append(b, courseByIDPrefix...)
	b = strconv.AppendInt(b, int64(courseID), 10)
	return string(b)
}

// BuildCourseBySubjectTermKey creates cache key for courses by subject and term
// PERF: Pre-allocates to avoid fmt.Sprintf overhead (estimated at ~50 chars)
func BuildCourseBySubjectTermKey(subjectID, term string) string {
	// Estimate: "course:subject_term:" (19) + len(subjectID) + ":" (1) + len(term)
	estimatedCap := 19 + len(subjectID) + 1 + len(term)
	b := make([]byte, 0, estimatedCap)
	b = append(b, courseBySubjectTermPrefix...)
	b = append(b, subjectID...)
	b = append(b, ':')
	b = append(b, term...)
	return string(b)
}

// BuildSubjectSearchKey creates cache key for subject search without fmt.Sprintf allocation
// PERF: Pre-allocates to avoid fmt.Sprintf overhead
func BuildSubjectSearchKey(subjectCode string) string {
	// Estimate: "subject:search:" (15) + len(subjectCode)
	estimatedCap := 15 + len(subjectCode)
	b := make([]byte, 0, estimatedCap)
	b = append(b, subjectSearchPrefix...)
	b = append(b, subjectCode...)
	return string(b)
}

// BuildClassByIDKey creates cache key for class by ID without fmt.Sprintf allocation
// PERF: Allocates once with estimated capacity, avoids repeated allocations from fmt.Sprintf
func BuildClassByIDKey(classID int32) string {
	// Estimate: "class:" (6 bytes) + int32 max 10 digits = ~16 bytes
	b := make([]byte, 0, 16)
	b = append(b, classByIDPrefix...)
	b = strconv.AppendInt(b, int64(classID), 10)
	return string(b)
}

// BuildClassesByCourseKey creates cache key for classes by course ID without fmt.Sprintf allocation
// PERF: Allocates once with estimated capacity, avoids repeated allocations from fmt.Sprintf
func BuildClassesByCourseKey(courseID int32) string {
	// Estimate: "classes:course:" (15 bytes) + int32 max 10 digits = ~25 bytes
	b := make([]byte, 0, 25)
	b = append(b, classesByCoursePrefix...)
	b = strconv.AppendInt(b, int64(courseID), 10)
	return string(b)
}

// BuildSchedulesByClassIDsKey creates cache key for schedules by class IDs
// PERF: Allocates once with estimated capacity
func BuildSchedulesByClassIDsKey(classIDs []int32) string {
	// Estimate: "schedules:classes:" (17 bytes) + estimated classIDs byte representation
	estimatedCap := 17 + len(classIDs)*12 // rough estimate for serialized IDs
	b := make([]byte, 0, estimatedCap)
	b = append(b, schedulesByClassIDsPrefix...)
	for i, id := range classIDs {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(id), 10)
	}
	return string(b)
}

// BuildStudentRegsKey creates cache key for student registrations within a period.
// Format: student_regs:{studentID}:{periodID}
// TTL: 10 seconds (StudentRegsTTL) — short because enrollments mutate frequently.
// Invalidation: After Enroll / Withdraw / ChangeClass.
func BuildStudentRegsKey(studentID string, periodID int32) string {
	// Estimate: "student_regs:" (13) + studentID (~10) + ":" (1) + int32 (10) ≈ 34
	estimatedCap := 13 + len(studentID) + 1 + 10
	b := make([]byte, 0, estimatedCap)
	b = append(b, studentRegsPrefix...)
	b = append(b, studentID...)
	b = append(b, ':')
	b = strconv.AppendInt(b, int64(periodID), 10)
	return string(b)
}

// BuildEnrolledSetKey creates Redis Set key for enrolled class IDs per student+period.
// Format: enrolled:{studentID}:{periodID}
// Data type: Redis Set (SADD/SISMEMBER/SREM) — members are int32 class IDs.
// When all members are integers, Redis uses intset encoding (compact, binary-search).
func BuildEnrolledSetKey(studentID string, periodID int32) string {
	// Estimate: "enrolled:" (9) + studentID (~10) + ":" (1) + int32 (10) ≈ 30
	estimatedCap := 9 + len(studentID) + 1 + 10
	b := make([]byte, 0, estimatedCap)
	b = append(b, enrolledSetPrefix...)
	b = append(b, studentID...)
	b = append(b, ':')
	b = strconv.AppendInt(b, int64(periodID), 10)
	return string(b)
}

// BuildClassSummaryKey creates cache key for class summary (GetClassById use case)
// Format: class:summary:{classID}
// TTL: 30 minutes (lightweight, stable data)
// Payload: ClassID, Instructor, Capacity, Schedules
func BuildClassSummaryKey(classID int32) string {
	b := make([]byte, 0, 29) // "class:summary:" (13) + int32 (10) = ~26
	b = append(b, classSummaryPrefix...)
	b = strconv.AppendInt(b, int64(classID), 10)
	return string(b)
}

// BuildClassDetailsKey creates cache key for class details (GetClassDetails use case)
// Format: class:details:{classID}
// TTL: 5 minutes (heavy payload, changes more frequently)
// Payload: All class fields + subject info
func BuildClassDetailsKey(classID int32) string {
	b := make([]byte, 0, 29) // "class:details:" (13) + int32 (10) = ~26
	b = append(b, classDetailsPrefix...)
	b = strconv.AppendInt(b, int64(classID), 10)
	return string(b)
}

// BuildClassesListKey creates cache key for classes list (GetClassesByCourseID use case)
// Format: classes:course:list:{courseID}
// TTL: 10 minutes (full list response with all schedules)
// Payload: Array of classes with all fields + schedules embedded
func BuildClassesListKey(courseID int32) string {
	b := make([]byte, 0, 33) // "classes:course:list:" (20) + int32 (10) = 30~
	b = append(b, classesListPrefix...)
	b = strconv.AppendInt(b, int64(courseID), 10)
	return string(b)
}