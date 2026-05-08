package dto

import (
	"time"
)

type CreateClassReq struct {
	SemesterID           int32  `json:"semester_id" validate:"required"`                  // ID của học kỳ
	CourseID             int32  `json:"course_id" validate:"required"`                    // ID của học phần
	ClassSemester        string `json:"class_semester" validate:"required"`               // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string `json:"group_class"`                                      // Nhóm lớp (nếu có)
	RoomID               int32  `json:"room_id,omitempty" swaggertype:"integer"`          // ID phòng học lý thuyết
	Language             string `json:"language"`                                         // Ngôn ngữ giảng dạy
	TheoryLecturer       string `json:"theory_lecturer,omitempty"`                        // Tên giảng viên lý thuyết
	PracticeLecturer     string `json:"practice_lecturer,omitempty"`                      // Tên giảng viên thực hành
	PracticeRoomID       int32  `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       int32  `json:"theory_capacity,omitempty"`                        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32  `json:"practice_capacity,omitempty"`                      // Sức chứa lớp thực hành
	TheoryInstructorID   string `json:"theory_instructor_id,omitempty"`                   // ID giảng viên lý thuyết
	PracticeInstructorID string `json:"practice_instructor_id,omitempty"`                 // ID giảng viên thực hành
}

type CreateClassRes struct {
	ClassID              int32     `json:"class_id"`                                               // ID của lớp
	SemesterID           int32     `json:"semester_id"`                                            // ID của học kỳ
	CourseID             int32     `json:"course_id"`                                              // ID của học phần
	ClassSemester        string    `json:"class_semester"`                                         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string    `json:"group_class"`                                            // Nhóm lớp (nếu có)
	RoomID               int32     `json:"room_id,omitempty" swaggertype:"integer"`                // ID phòng học lý thuyết
	Language             string    `json:"language"`                                               // Ngôn ngữ giảng dạy
	TheoryLecturer       string    `json:"theory_lecturer,omitempty"`                              // Tên giảng viên lý thuyết
	PracticeLecturer     string    `json:"practice_lecturer,omitempty"`                            // Tên giảng viên thực hành
	PracticeRoomID       int32     `json:"practice_room_id,omitempty" swaggertype:"integer"`       // ID phòng thực hành
	TheoryCapacity       int32     `json:"theory_capacity"`                                        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32     `json:"practice_capacity"`                                      // Sức chứa lớp thực hành
	TheoryInstructorID   string    `json:"theory_instructor_id,omitempty" swaggertype:"integer"`   // ID giảng viên lý thuyết
	PracticeInstructorID string    `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	CreatedAt            time.Time `json:"created_at" swaggertype:"string" format:"date-time"`
	UpdatedAt            time.Time `json:"updated_at" swaggertype:"string" format:"date-time"`
}

type UpdateClassReq struct {
	ClassID              int32   `json:"class_id" validate:"required"`                     // ID của lớp cần cập nhật
	SemesterID           int32   `json:"semester_id" validate:"required"`                  // ID của học kỳ
	CourseID             int32   `json:"course_id" validate:"required"`                    // ID của học phần
	ClassSemester        string  `json:"class_semester" validate:"required"`               // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string  `json:"group_class"`                                      // Nhóm lớp (nếu có)
	RoomID               *int32  `json:"room_id,omitempty" swaggertype:"integer"`          // ID phòng học lý thuyết
	Language             string  `json:"language"`                                         // Ngôn ngữ giảng dạy
	TheoryLecturer       *string `json:"theory_lecturer,omitempty"`                        // Tên giảng viên lý thuyết
	PracticeLecturer     *string `json:"practice_lecturer,omitempty"`                      // Tên giảng viên thực hành
	PracticeRoomID       *int32  `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       *int32  `json:"theory_capacity,omitempty"`                        // Sức chứa lớp lý thuyết
	PracticeCapacity     *int32  `json:"practice_capacity,omitempty"`                      // Sức chứa lớp thực hành
	TheoryInstructorID   *string `json:"theory_instructor_id,omitempty"`                   // ID giảng viên lý thuyết
	PracticeInstructorID *string `json:"practice_instructor_id,omitempty"`                 // ID giảng viên thực hành
}

type UpdateClassRes struct {
	ClassID              int32     `json:"class_id"`                                               // ID của lớp
	SemesterID           int32     `json:"semester_id"`                                            // ID của học kỳ
	CourseID             int32     `json:"course_id"`                                              // ID của học phần
	ClassSemester        string    `json:"class_semester"`                                         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string    `json:"group_class"`                                            // Nhóm lớp (nếu có)
	RoomID               int32     `json:"room_id,omitempty" swaggertype:"integer"`                // ID phòng học lý thuyết
	Language             string    `json:"language"`                                               // Ngôn ngữ giảng dạy
	TheoryLecturer       string    `json:"theory_lecturer,omitempty"`                              // Tên giảng viên lý thuyết
	PracticeLecturer     string    `json:"practice_lecturer,omitempty"`                            // Tên giảng viên thực hành
	PracticeRoomID       int32     `json:"practice_room_id,omitempty" swaggertype:"integer"`       // ID phòng thực hành
	TheoryCapacity       int32     `json:"theory_capacity"`                                        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32     `json:"practice_capacity"`                                      // Sức chứa lớp thực hành
	TheoryInstructorID   string    `json:"theory_instructor_id,omitempty" swaggertype:"integer"`   // ID giảng viên lý thuyết
	PracticeInstructorID string    `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	CreatedAt            time.Time `json:"created_at" swaggertype:"string" format:"date-time"`
	UpdatedAt            time.Time `json:"updated_at" swaggertype:"string" format:"date-time"`
}

type GetClassRes struct {
	ClassID              int32  `json:"class_id"`                                               // ID của lớp
	SemesterID           int32  `json:"semester_id"`                                            // ID của học kỳ
	CourseID             int32  `json:"course_id"`                                              // ID của học phần
	ClassSemester        string `json:"class_semester"`                                         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string `json:"group_class"`                                            // Nhóm lớp (nếu có)
	RoomID               int32  `json:"room_id,omitempty" swaggertype:"integer"`                // ID phòng học lý thuyết
	Language             string `json:"language"`                                               // Ngôn ngữ giảng dạy
	TheoryLecturer       string `json:"theory_lecturer,omitempty"`                              // Tên giảng viên lý thuyết
	PracticeLecturer     string `json:"practice_lecturer,omitempty"`                            // Tên giảng viên thực hành
	PracticeRoomID       int32  `json:"practice_room_id,omitempty" swaggertype:"integer"`       // ID phòng thực hành
	TheoryCapacity       int32  `json:"theory_capacity"`                                        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32  `json:"practice_capacity"`                                      // Sức chứa lớp thực hành
	ClassEnrollment      int32  `json:"class_enrollment"`                                       // Số lượng sinh viên đã đăng ký
	TheoryInstructorID   string `json:"theory_instructor_id,omitempty" swaggertype:"integer"`   // ID giảng viên lý thuyết
	PracticeInstructorID string `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	// CreatedAt            time.Time            `json:"created_at" swaggertype:"string" format:"date-time"`
	// UpdatedAt            time.Time            `json:"updated_at" swaggertype:"string" format:"date-time"`
	Schedules []GetScheduleRes `json:"schedules,omitempty"` // Lịch học của lớp
}

type DeleteClassReq struct {
	ClassID int32 `json:"class_id" validate:"required"` // ID của lớp cần xóa
}

type ClassDetailsRes struct {
	ClassId              int32            `json:"class_id"`
	SubjectName          string           `json:"subject_name"`
	SubjectId            string           `json:"subject_id"`
	Language             string           `json:"language"`
	GroupClass           string           `json:"group_class"`
	TheoryLecturer       string           `json:"theory_lecturer"`
	PracticeGroup        string           `json:"practice_group"`
	PracticeLecturer     string           `json:"practice_lecturer"`
	TheoryCapacity       int32            `json:"theory_capacity"`
	PracticeCapacity     int32            `json:"practice_capacity"`
	ClassEnrollment      int32            `json:"class_enrollment"` // Số lượng sinh viên đã đăng ký
	TheoryInstructorID   string           `json:"theory_instructor_id"`
	PracticeInstructorID string           `json:"practice_instructor_id"`
	Schedules            []GetScheduleRes `json:"schedules,omitempty"` // Lịch học của lớp
}

type MessageRes struct {
	Message string `json:"message"`
}

type ClassFactRes struct {
	ClassID          int32  `json:"class_id"`
	TheoryCapacity   int32  `json:"theory_capacity"`
	PracticeCapacity int32  `json:"practice_capacity"`
	SubjectID        string `json:"subject_id"`
	SubjectCredits   int16  `json:"subject_credits"`
	SubjectLevel     int16  `json:"subject_level"`
}

// EnrollmentFactsRes contains ALL facts needed for enrollment decision in one response
// This replaces 4 separate service calls with 1 optimized call
type EnrollmentFactsRes struct {
	// === Class Facts ===
	ClassID          int32  `json:"class_id"`
	TheoryCapacity   int32  `json:"theory_capacity"`
	PracticeCapacity int32  `json:"practice_capacity"`
	SubjectID        string `json:"subject_id"`
	SubjectCredits   int32  `json:"subject_credits"`
	SubjectLevel     int32  `json:"subject_level"`

	// === Student's Passed Subjects (for prerequisite checking) ===
	PassedSubjectsMask []uint64 `json:"passed_subjects_mask"`
	PassedSubjectIDs   []string `json:"passed_subject_ids"`
	TotalCreditsEarned float64  `json:"total_credits_earned"`

	// === Subject's Prerequisite Requirements ===
	SubjectBitmaskIndex int32    `json:"subject_bitmask_index"`
	RequiredMask        []uint64 `json:"required_mask"`
	ParallelMask        []uint64 `json:"parallel_mask"`
	RecommendedMask     []uint64 `json:"recommended_mask"`

	// === Registering Subjects Mask (for parallel prerequisite checking) ===
	RegisteringSubjectsMask []uint64 `json:"registering_subjects_mask"`
}
