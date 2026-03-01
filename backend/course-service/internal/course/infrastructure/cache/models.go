package cache

// ============================================================================
// CACHE MODELS - Read-Optimized Projections for Redis
// ============================================================================
// USE CASE 1: Student browsing available courses by subject + semester
// ============================================================================

// CacheableCourseSummary is read model for quick course lookup
// Used by: GetCourseBySubjectIdAndTerm() -> student sees all classes of a subject
type CacheableCourseSummary struct {
	CourseID          int32  `json:"course_id"`
	SubjectID         string `json:"subject_id"`
	SemesterID    int32 `json:"semester_id"`
	// Denormalized: helps avoid JOIN with subject table
	SubjectTitle string `json:"subject_title"`
}

type CacheableSearchCourse struct {
	CourseID          int32  `json:"course_id"`
	SubjectID         string `json:"subject_id"`
	SemesterID    int32 `json:"semester_id"`
	// Denormalized: helps avoid JOIN with subject table
	SubjectTitle string `json:"subject_title"`
	SubjectCredit int32 `json:"subject_credit"`
}

// CacheableCourseList wraps multiple summaries for bulk cache hit
// Pattern: Cache entire course list per (subject_id, semester) tuple
// Key: "course:subject_term:{subjectID}:{semester}"
// TTL: 3 minutes (CourseListTTL)
// Invalidation: When course enrollment changes (CourseEnrolled event)

// ============================================================================
// USE CASE 2: Student viewing full course details before enrollment
// ============================================================================

// CacheableFullCourseInfo is enriched read model for course detail page
// Used by: GetFullCourseInfoById() -> student sees detailed course info
type CacheableFullCourseInfo struct {
	CourseID                              int32   `json:"course_id"`
	SubjectID                             string  `json:"subject_id"`
	SemesterID                        int32   `json:"semester_id"`
	SubjectTitle                          string  `json:"subject_title"`
	SubjectCredit                         int32   `json:"subject_credit"`
	SubjectGraduationType                 string  `json:"subject_graduation_type"`
	SubjectRequiredAccumulatedCreditRatio float64 `json:"subject_required_accumulated_credit_ratio"`
	SubjectForeignLanguageRequired        bool    `json:"subject_foreign_language_required"`
	SubjectNote                           string  `json:"subject_note"`
	SubjectLevel                          int32   `json:"subject_level"`
}

// Key: "course:full:{courseID}"
// TTL: 10 minutes (CouresDetailTTL) - changes less frequently
// Invalidation: When course or subject updated (CourseUpdated / SubjectUpdated event)

// ============================================================================
// USE CASE 3: Search subject by code (autocomplete / course discovery)
// ============================================================================

// CacheableSubjectSummary for search results and quick lookup
// Used by: SearchSubjectsByCode() -> autocomplete suggestions
type CacheableSubjectSummary struct {
	SubjectID     string `json:"subject_id"`
	SubjectTitle  string `json:"subject_title"`
	SubjectCredit int32  `json:"subject_credit"`
	SubjectNote   string `json:"subject_note"`
}

// Key: "subject:search:{code}"
// TTL: 30 seconds (SubjectSearchTTL) - search results can be stale
// Invalidation: When subject master data changes (rare)

// ============================================================================
// USE CASE 4: Class availability check (schedule conflict detection)
// ============================================================================

// CacheableClassSchedule for detecting schedule conflicts
// Used by: Implicit in registration-service (cross-service call)
type CacheableClassSchedule struct {
	ScheduleID   int32  `json:"schedule_id"`
	ClassID      int32  `json:"class_id"`
	SubjectID    string `json:"subject_id"`
	ClassGroup   string `json:"class_group"`
	DayOfWeek    int16  `json:"day_of_week"`      // 0=Monday, 6=Sunday
	PeriodStart  int16  `json:"period_start"`     // Period number (1-10)
	PeriodEnd    int16  `json:"period_end"`
	RoomName     string `json:"room_name"`        // Denormalized
	RoomBuilding string `json:"room_building"`    // Denormalized
	Campus       string `json:"campus"`           // Denormalized
	Weeks        string `json:"weeks"`            // "1-15" or "1-7,9-15"
	SubjectTitle string `json:"subject_title"`    // Denormalized for display
}

// Key: "class:schedule:{classID}"
// TTL: 5 minutes (changes when schedule updated - rare after semester starts)
// Invalidation: When schedule updated (ScheduleCreated/Updated event)

// ============================================================================
// USE CASE 5: Class details + enrollment info (enrollment page preview)
// ============================================================================

// CacheableClassDetail combines class + instructor + capacity for enrollment preview
// Used by: Implicit in UI before student clicks enroll
type CacheableClassDetail struct {
	ClassID              int32  `json:"class_id"`
	CourseID             int32  `json:"course_id"`
	SubjectID            string `json:"subject_id"`
	SubjectTitle         string `json:"subject_title"`    // Denormalized
	GroupClass           string `json:"group_class"`
	Language             string `json:"language"`
	TheoryLecturer       string `json:"theory_lecturer"`
	PracticeLecturer     string `json:"practice_lecturer"`
	TheoryCapacity       int32  `json:"theory_capacity"`
	PracticeCapacity     int32  `json:"practice_capacity"`
}

// Key: "class:detail:{classID}"
// TTL: 5 minutes
// Invalidation: When class info or lecturer changes

// ============================================================================
// USE CASE 6: Class summary for course browsing (lightweight projection)
// ============================================================================

// CacheableClassSummary is lightweight projection for course > classes browsing
// Used by: GetClassesByCourseID() -> students see all classes of a course
type CacheableClassSummary struct {
	ClassID              int32  `json:"class_id"`
	GroupClass           string `json:"group_class"`
	Language             string `json:"language"`
	TheoryLecturer       string `json:"theory_lecturer"`
	PracticeLecturer     string `json:"practice_lecturer"`
	TheoryCapacity       int32  `json:"theory_capacity"`
	PracticeCapacity     int32  `json:"practice_capacity"`
	TheoryInstructorID   string `json:"theory_instructor_id"`
	PracticeInstructorID string `json:"practice_instructor_id"`
}

// Key: "classes:course:{courseID}"
// TTL: 3 minutes (CourseListTTL) - same as course list
// Invalidation: When class roster changes

// ============================================================================
// USE CASE 7: Schedule list for timetable view
// ============================================================================

// CacheableScheduleSummary for schedule listing (timetable display)
// Used by: GetSchedulesByClassIDs() -> student timetable preview
type CacheableScheduleSummary struct {
	ScheduleID   int32  `json:"schedule_id"`
	ClassID      int32  `json:"class_id"`
	SubjectID    string `json:"subject_id"`
	SubjectTitle string `json:"subject_title"`
	ClassGroup   string `json:"class_group"`
	DayOfWeek    int16  `json:"day_of_week"`
	PeriodStart  int16  `json:"period_start"`
	PeriodEnd    int16  `json:"period_end"`
	RoomID       int32  `json:"room_id"`
	RoomName     string `json:"room_name"`
	RoomBuilding string `json:"room_building"`
	Campus       string `json:"campus"`
	Weeks        string `json:"weeks"`
	WeeksMask    int64  `json:"weeks_mask"` // Bitmask: bit (week-1) = 1 if schedule occurs in that week
}

// Key: "schedules:classes:{classID1},{classID2},...{classIDN}"
// TTL: 5 minutes
// Invalidation: When schedule updated

// ============================================================================
// USE CASE 8: Full classes list with schedules (GetClassesByCourseID response)
// ============================================================================

// CacheableClassesListResponse caches COMPLETE GetClassesByCourseID response
// Used by: GetClassesByCourseID() -> students see ALL classes of a course WITH timetables
// Key difference from CacheableClassSummary:
//   - Includes full schedules array (NOT just instructor/capacity summary)
//   - Eliminates need for separate schedule service call on cache hit
type CacheableClassesListResponse struct {
	Classes []CacheableClassWithSchedules `json:"classes"`
}

// CacheableClassWithSchedules represents a single class in the list response
type CacheableClassWithSchedules struct {
	ClassID              int32                       `json:"class_id"`
	SemesterID           int32                       `json:"semester_id"`
	CourseID             int32                       `json:"course_id"`
	ClassSemester        string                      `json:"class_semester"`
	GroupClass           string                      `json:"group_class"`
	RoomID               int32                       `json:"room_id"`
	Language             string                      `json:"language"`
	TheoryLecturer       string                      `json:"theory_lecturer"`
	PracticeLecturer     string                      `json:"practice_lecturer"`
	PracticeRoomID       int32                       `json:"practice_room_id"`
	TheoryCapacity       int32                       `json:"theory_capacity"`
	PracticeCapacity     int32                       `json:"practice_capacity"`
	TheoryInstructorID   string                      `json:"theory_instructor_id"`
	PracticeInstructorID string                      `json:"practice_instructor_id"`
	CreatedAt            string                      `json:"created_at"` // ISO 8601
	UpdatedAt            string                      `json:"updated_at"` // ISO 8601
	Schedules            []CacheableScheduleSummary  `json:"schedules"`  // KEY: full schedules embedded!
}

// Key: "classes:course:{courseID}"
// TTL: 3 minutes (ClassListTTL)
// Invalidation: When class roster changes OR schedule changes OR instructor changes

// CacheableClassSummaryWithSchedules caches GetClassById response
// Format: class:summary:v1:{classID}
// TTL: 30 minutes (lightweight, stable)
// Payload: Instructor + Capacity + ALL Schedules (no separate schedule call needed)
type CacheableClassSummaryWithSchedules struct {
	ClassID              int32                      `json:"class_id"`
	SemesterID           int32                      `json:"semester_id"`
	CourseID             int32                      `json:"course_id"`
	ClassSemester        string                     `json:"class_semester"`
	GroupClass           string                     `json:"group_class"`
	RoomID               int32                      `json:"room_id"`
	Language             string                     `json:"language"`
	TheoryLecturer       string                     `json:"theory_lecturer"`
	PracticeLecturer     string                     `json:"practice_lecturer"`
	PracticeRoomID       int32                      `json:"practice_room_id"`
	TheoryCapacity       int32                      `json:"theory_capacity"`
	PracticeCapacity     int32                      `json:"practice_capacity"`
	TheoryInstructorID   string                     `json:"theory_instructor_id"`
	PracticeInstructorID string                     `json:"practice_instructor_id"`
	CreatedAt            string                     `json:"created_at"` // ISO 8601
	UpdatedAt            string                     `json:"updated_at"` // ISO 8601
	Schedules            []CacheableScheduleSummary `json:"schedules"`  // EMBEDDED for 1-hit cache
}

// CacheableClassFullDetails caches GetClassDetails response
// Format: class:details:v1:{classID}
// TTL: 5 minutes (heavier, changes more)
// Payload: ClassDetailsRes equivalent (all fields student needs)
type CacheableClassFullDetails struct {
	ClassID              int32                      `json:"class_id"`
	SemesterID           int32                      `json:"semester_id"`
	CourseID             int32                      `json:"course_id"`
	ClassSemester        string                     `json:"class_semester"`
	GroupClass           string                     `json:"group_class"`
	RoomID               int32                      `json:"room_id"`
	Language             string                     `json:"language"`
	TheoryLecturer       string                     `json:"theory_lecturer"`
	PracticeLecturer     string                     `json:"practice_lecturer"`
	PracticeRoomID       int32                      `json:"practice_room_id"`
	TheoryCapacity       int32                      `json:"theory_capacity"`
	PracticeCapacity     int32                      `json:"practice_capacity"`
	EnrollmentCount      int32                      `json:"enrollment_count"`      // Cached enrollment count
	TheoryInstructorID   string                     `json:"theory_instructor_id"`
	PracticeInstructorID string                     `json:"practice_instructor_id"`
	CreatedAt            string                     `json:"created_at"` // ISO 8601
	UpdatedAt            string                     `json:"updated_at"` // ISO 8601
	SubjectID            string                     `json:"subject_id"`
	SubjectName          string                     `json:"subject_name"`
	// All fields needed for ClassDetailsRes
}

// CacheableClassesListFullResponse caches GetClassesByCourseID response
// Format: classes:course:list:v1:{courseID}
// TTL: 10 minutes (full list payload)
// Payload: Complete list with all fields + schedules per class (no extra DB calls on cache hit)
type CacheableClassesListFullResponse struct {
	Classes []CacheableClassFullInList `json:"classes"`
}

// CacheableClassFullInList represents a single class in the full list response
type CacheableClassFullInList struct {
	ClassID              int32                      `json:"class_id"`
	SemesterID           int32                      `json:"semester_id"`
	CourseID             int32                      `json:"course_id"`
	ClassSemester        string                     `json:"class_semester"`
	GroupClass           string                     `json:"group_class"`
	RoomID               int32                      `json:"room_id"`
	Language             string                     `json:"language"`
	TheoryLecturer       string                     `json:"theory_lecturer"`
	PracticeLecturer     string                     `json:"practice_lecturer"`
	PracticeRoomID       int32                      `json:"practice_room_id"`
	TheoryCapacity       int32                      `json:"theory_capacity"`
	PracticeCapacity     int32                      `json:"practice_capacity"`
	TheoryInstructorID   string                     `json:"theory_instructor_id"`
	PracticeInstructorID string                     `json:"practice_instructor_id"`
	ClassEnrollment      int32                      `json:"class_enrollment"` // Added field
	CreatedAt            string                     `json:"created_at"` // ISO 8601
	UpdatedAt            string                     `json:"updated_at"` // ISO 8601
	Schedules            []CacheableScheduleSummary `json:"schedules"`  // EMBEDDED
}

// ============================================================================
// ENROLLMENT FACTS CACHE MODELS
// ============================================================================

// CacheableClassFact caches class capacity and subject info for enrollment validation
// Format: classfact:{class_id}
// TTL: 1 hour (ClassFactTTL) - rarely changes during registration period
// Use case: Enrollment capacity checking
type CacheableClassFact struct {
	ClassID          int32  `json:"class_id"`
	TheoryCapacity   int32  `json:"theory_capacity"`
	PracticeCapacity int32  `json:"practice_capacity"`
	SubjectID        string `json:"subject_id"`
	SubjectCredits   int16  `json:"subject_credits"`
	SubjectLevel     int16  `json:"subject_level"`
}

// CacheableSubjectPrereqMask caches prerequisite bitmasks for O(1) validation
// Format: subject:prereq:{subject_id}
// TTL: 24 hours (SubjectPrereqMaskTTL) - curriculum data is static
// Use case: Prerequisite checking during enrollment
type CacheableSubjectPrereqMask struct {
	SubjectID       string   `json:"subject_id"`
	BitmaskIndex    int16    `json:"bitmask_index"`     // This subject's bit position
	RequiredMask    []uint64 `json:"required_mask"`     // Dynamic bitmask of tiên quyết subjects
	ParallelMask    []uint64 `json:"parallel_mask"`     // Dynamic bitmask of song hành subjects
	RecommendedMask []uint64 `json:"recommended_mask"` // Dynamic bitmask of recommended subjects
}

// CacheableStudentPassedMask caches student's academic progress for enrollment validation
// Format: student:passed:{student_id}
// TTL: 5 minutes (StudentPassedMaskTTL) - may change when grades finalized
// Use case: Prerequisite and credit validation during enrollment
type CacheableStudentPassedMask struct {
	StudentID          string   `json:"student_id"`
	PassedSubjectsMask []uint64 `json:"passed_subjects_mask"` // Dynamic bitmask of passed subjects
	PassedSubjectIDs   []string `json:"passed_subject_ids"`   // List of passed subject IDs
	TotalCreditsEarned float64  `json:"total_credits_earned"` // Total credits accumulated
}