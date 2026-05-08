package cache

import (
	"sort"
	"strconv"
	"strings"

	"github.com/cespare/xxhash/v2"
)

const (
	// Cache key prefixes
	fullCourseInfoPrefix          = "course:full:"
	courseByIDPrefix              = "course:"
	courseBySubjectSemesterPrefix = "course:by_subject_semester:"
	subjectSearchPrefix           = "subject:search:"
	classByIDPrefix               = "class:"
	classesByCoursePrefix         = "classes:course:"
	schedulesByClassIDsPrefix     = "schedules:classes:"

	// New: Use-case specific prefixes with version
	classSummaryPrefix = "class:summary:"       // GetClassById: lightweight with schedules
	classDetailsPrefix = "class:details:"       // GetClassDetails: full details
	classesListPrefix  = "classes:course:list:" // GetClassesByCourseID: list with all fields

	// Enrollment counts cache: per-course
	enrollmentCountsPrefix = "enrollment:counts:course:"

	// Enrollment facts cache keys (Tier 1 optimization)
	classFactPrefix         = "classfact:"      // ClassFact by class_id (1h TTL)
	subjectPrereqMaskPrefix = "subject:prereq:" // SubjectPrerequisiteMasks by subject_id (24h TTL - curriculum data)
	studentPassedMaskPrefix = "student:passed:" // StudentPassedSubjectsMask by student_id (5min TTL)

	// Sentinel value for not found results to prevent negative caching issues
	NotFoundSentinel = "NOT_FOUND"
)

func BuildFullCourseInfoKey(courseID int32) string {
	return fullCourseInfoPrefix + itoa(courseID)
}

func BuildCourseByIDKey(courseID int32) string {
	return courseByIDPrefix + itoa(courseID)
}

func BuildCourseBySubjectSemesterKey(subjectID string, semesterID int32) string {
	return courseBySubjectSemesterPrefix + subjectID + ":" + itoa(semesterID)
}

func BuildSubjectSearchKey(subjectCode string) string {
	return subjectSearchPrefix + subjectCode
}

func BuildClassByIDKey(classID int32) string {
	return classByIDPrefix + itoa(classID)
}

func BuildClassesByCourseKey(courseID int32) string {
	return classesByCoursePrefix + itoa(courseID)
}

func BuildSchedulesByClassesKey(classIDs []int32) string {
	sort.Slice(classIDs, func(i, j int) bool { return classIDs[i] < classIDs[j] })

	b := strings.Builder{}
	for _, id := range classIDs {
		b.WriteString(itoa(id))
		b.WriteByte(',')
	}

	sum := xxhash.Sum64String(b.String())
	return schedulesByClassIDsPrefix + strconv.FormatUint(sum, 10)
}

func BuildClassSummaryKey(classID int32) string {
	return classSummaryPrefix + itoa(classID)
}

func BuildClassDetailsKey(classID int32) string {
	return classDetailsPrefix + itoa(classID)
}

func BuildClassesListKey(courseID int32) string {
	return classesListPrefix + itoa(courseID)
}

// Build enrollment counts cache key for a course
func BuildEnrollmentCountsCacheKey(courseID int32) string {
	return enrollmentCountsPrefix + itoa(courseID)
}

// BuildClassFactKey builds cache key for ClassFact
// Format: classfact:{class_id}
// TTL: 1 hour (class info rarely changes during registration)
func BuildClassFactKey(classID int32) string {
	return classFactPrefix + itoa(classID)
}

// BuildSubjectPrereqMaskKey builds cache key for SubjectPrerequisiteMasks
// Format: subject:prereq:{subject_id}
// TTL: 24 hours (curriculum prerequisite data is static)
func BuildSubjectPrereqMaskKey(subjectID string) string {
	return subjectPrereqMaskPrefix + subjectID
}

// BuildStudentPassedMaskKey builds cache key for student's passed subjects mask
// Format: student:passed:{student_id}
// TTL: 5 minutes (changes after grades are finalized)
func BuildStudentPassedMaskKey(studentID string) string {
	return studentPassedMaskPrefix + studentID
}

func itoa(v int32) string {
	return strconv.Itoa(int(v))
}
func BuildSubjectFactKey(subjectID string) string {
	return "course_service:subject:fact:" + subjectID
}
