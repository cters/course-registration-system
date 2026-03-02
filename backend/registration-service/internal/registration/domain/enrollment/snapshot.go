package enrollment

import "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"

type EnrollmentSnapshot struct {
	StudentID      string     // MSSV
	StudentType    string     // Mã chương trình ("CQ", "VLVH")
	AcademicStatus string	 // Tình trạng học tập ("GOOD", "EXCELLENT")
	TotalCredits   int    // Tổng tín chỉ tích lũy
	EnrolledCredit int // Tín chỉ đã ĐK trong kỳ
	MaxAllowedCredits int      // Giới hạn tín chỉ
	AcademicYear   int    // Năm học của SV (1,2,3,4)

	// ════════════════════════════════════════════════════════════════════════
	// Course & Class Facts (Pre-computed từ Course Service)
	// ════════════════════════════════════════════════════════════════════════
	CourseID       string // Mã môn học (e.g., "CO2003")
	ClassID        int32  // ID lớp học phần
	SubjectCredits int    // Số tín chỉ của môn học
	CapacityLeft   int    // Số chỗ còn lại
	SubjectLevel    int    // 1=Đại cương, 2=Cơ sở, 3=Chuyên ngành
	TheoryCapacity int   

	// Bitmask cho prerequisite check O(1) - internal only
	RequiresMask []uint64 // Dynamic bitmask môn tiên quyết
	ParallelMask []uint64 // Dynamic bitmask môn song hành

	// ════════════════════════════════════════════════════════════════════════
	// Pre-computed Lookup Data (internal only)
	// ════════════════════════════════════════════════════════════════════════
	StudentPassedMask       []uint64  // Dynamic bitmask các môn đã pass
	RegisteringSubjectsMask []uint64  // Dynamic bitmask các môn đang ĐK
	ExistingClassIDs        []int32 // Class IDs đã ĐK (for schedule conflict)
	// ExistingRegistrations is the full list of registrations fetched during Build().
	// Kept in snapshot so post-commit write-through can append to it without extra Redis/DB round-trip.
	ExistingRegistrations []*entity.Registration}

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
	}
}
