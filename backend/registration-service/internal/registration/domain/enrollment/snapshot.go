package enrollment

// ============================================================================
// EnrollmentSnapshot - Immutable Input for Rule Evaluation
// ===========================================================================

// EnrollmentSnapshot chứa tất cả dữ liệu cần thiết để ra quyết định đăng ký
// CRITICAL: Struct này phải IMMUTABLE - không được modify sau khi tạo
type EnrollmentSnapshot struct {
	// ════════════════════════════════════════════════════════════════════════
	// Student Facts (Pre-computed từ Auth Service)
	// json:"-" = Internal only (hard rules), không gửi JDM
	// json:"name" = Shared (hard rules + JDM)
	// ════════════════════════════════════════════════════════════════════════
	StudentID      string `json:"student_id"`       // MSSV
	StudentType    string `json:"student_type"`     // Mã chương trình ("CQ", "VLVH")
	AcademicStatus string `json:"academic_status"` // Tình trạng học tập ("GOOD", "EXCELLENT")
	TotalCredits   int    `json:"total_credits"`    // Tổng tín chỉ tích lũy
	EnrolledCredit int    `json:"registered_credits"` // Tín chỉ đã ĐK trong kỳ
	MaxAllowedCredits int `json:"max_credits"`      // Giới hạn tín chỉ
	AcademicYear   int    `json:"academic_year"`    // Năm học của SV (1,2,3,4)

	// ════════════════════════════════════════════════════════════════════════
	// Course & Class Facts (Pre-computed từ Course Service)
	// ════════════════════════════════════════════════════════════════════════
	CourseID       string `json:"subject_id"`     // Mã môn học (e.g., "CO2003")
	ClassID        int32  `json:"class_id"`       // ID lớp học phần
	SubjectCredits int    `json:"subject_credits"` // Số tín chỉ của môn học
	CapacityLeft   int    `json:"capacity_left"`  // Số chỗ còn lại
	SubjectLevel    int    `json:"subject_level"`   // 1=Đại cương, 2=Cơ sở, 3=Chuyên ngành
	TheoryCapacity int    `json:"-"`

	// Bitmask cho prerequisite check O(1) - internal only
	RequiresMask uint64 `json:"-"` // Bitmask môn tiên quyết
	ParallelMask uint64 `json:"-"` // Bitmask môn song hành

	// ════════════════════════════════════════════════════════════════════════
	// Pre-computed Lookup Data (internal only)
	// ════════════════════════════════════════════════════════════════════════
	StudentPassedMask       uint64  `json:"-"` // Bitmask các môn đã pass
	RegisteringSubjectsMask uint64  `json:"-"` // Bitmask các môn đang ĐK
	ExistingClassIDs        []int32 `json:"-"` // Class IDs đã ĐK (for schedule conflict)

	// ════════════════════════════════════════════════════════════════════════
	// Derived fields for JDM (computed from bitmasks)
	// ════════════════════════════════════════════════════════════════════════
	MeetsPrerequisites bool `json:"meets_prerequisites"` // Đủ môn tiên quyết
	MeetsCorequisites  bool `json:"meets_corequisites"`  // Đủ môn song hành
	NoScheduleConflict bool `json:"no_schedule_conflict"` // Không xung đột lịch
}

// ════════════════════════════════════════════════════════════════════════════
// JDM CONVERSION - Explicit map for Decision Service
// ════════════════════════════════════════════════════════════════════════════

func (s *EnrollmentSnapshot) ToJDMInput() map[string]any {
	return map[string]any{
		// Student
		"student_id":         s.StudentID,
		"student_type":       s.StudentType,
		"academic_status":    s.AcademicStatus,
		"total_credits":      s.TotalCredits,
		"registered_credits": s.EnrolledCredit,
		"max_credits":        s.MaxAllowedCredits,
		"academic_year":      s.AcademicYear,

		// Course
		"subject_id":     s.CourseID,
		"class_id":       s.ClassID,
		"subject_credits": s.SubjectCredits,
		"capacity_left":  s.CapacityLeft,
		"subject_level":   s.SubjectLevel,

		// Derived (pre-computed booleans for JDM)
		"meets_prerequisites":   s.MeetsPrerequisites,
		"meets_corequisites":    s.MeetsCorequisites,
		"no_schedule_conflict":  s.NoScheduleConflict,
	}
}
