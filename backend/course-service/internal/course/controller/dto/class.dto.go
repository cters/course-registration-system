package dto

import (
	"time"
)

type CreateClassReq struct {
	SemesterID           int32   `json:"semester_id" validate:"required"`            // ID của học kỳ
	CourseID             int32   `json:"course_id" validate:"required"`              // ID của học phần
	ClassSemester        string  `json:"class_semester" validate:"required"`         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string  `json:"group_class"`                                // Nhóm lớp (nếu có)
	RoomID               int32  `json:"room_id,omitempty" swaggertype:"integer"`    // ID phòng học lý thuyết
	Language             string  `json:"language"`                                   // Ngôn ngữ giảng dạy
	TheoryLecturer       string `json:"theory_lecturer,omitempty"`                  // Tên giảng viên lý thuyết
	PracticeLecturer     string `json:"practice_lecturer,omitempty"`                // Tên giảng viên thực hành
	PracticeRoomID       int32  `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       int32  `json:"theory_capacity,omitempty"`                  // Sức chứa lớp lý thuyết
	PracticeCapacity     int32  `json:"practice_capacity,omitempty"`                // Sức chứa lớp thực hành
	TheoryInstructorID   string `json:"theory_instructor_id,omitempty"` // ID giảng viên lý thuyết
	PracticeInstructorID string `json:"practice_instructor_id,omitempty"` // ID giảng viên thực hành
}

type CreateClassRes struct {
	ClassID              int32     `json:"class_id"`               // ID của lớp
	SemesterID           int32     `json:"semester_id"`            // ID của học kỳ
	CourseID             int32     `json:"course_id"`              // ID của học phần
	ClassSemester        string    `json:"class_semester"`         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string    `json:"group_class"`            // Nhóm lớp (nếu có)
	RoomID               int32    `json:"room_id,omitempty" swaggertype:"integer"`    // ID phòng học lý thuyết
	Language             string   `json:"language"`               // Ngôn ngữ giảng dạy
	TheoryLecturer       string   `json:"theory_lecturer,omitempty"`                  // Tên giảng viên lý thuyết
	PracticeLecturer     string   `json:"practice_lecturer,omitempty"`                // Tên giảng viên thực hành
	PracticeRoomID       int32    `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       int32    `json:"theory_capacity"`        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32    `json:"practice_capacity"`      // Sức chứa lớp thực hành
	TheoryInstructorID   string    `json:"theory_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên lý thuyết
	PracticeInstructorID string    `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	CreatedAt            time.Time `json:"created_at" swaggertype:"string" format:"date-time"`
	UpdatedAt            time.Time `json:"updated_at" swaggertype:"string" format:"date-time"`
}

type UpdateClassReq struct {
	ClassID              int32   `json:"class_id" validate:"required"`               // ID của lớp cần cập nhật
	SemesterID           int32   `json:"semester_id" validate:"required"`            // ID của học kỳ
	CourseID             int32   `json:"course_id" validate:"required"`              // ID của học phần
	ClassSemester        string  `json:"class_semester" validate:"required"`         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string  `json:"group_class"`                                // Nhóm lớp (nếu có)
	RoomID               *int32  `json:"room_id,omitempty" swaggertype:"integer"`    // ID phòng học lý thuyết
	Language             string  `json:"language"`                                   // Ngôn ngữ giảng dạy
	TheoryLecturer       *string `json:"theory_lecturer,omitempty"`                  // Tên giảng viên lý thuyết
	PracticeLecturer     *string `json:"practice_lecturer,omitempty"`                // Tên giảng viên thực hành
	PracticeRoomID       *int32  `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       *int32  `json:"theory_capacity,omitempty"`                  // Sức chứa lớp lý thuyết
	PracticeCapacity     *int32  `json:"practice_capacity,omitempty"`                // Sức chứa lớp thực hành
	TheoryInstructorID   *string `json:"theory_instructor_id,omitempty"` // ID giảng viên lý thuyết
	PracticeInstructorID *string `json:"practice_instructor_id,omitempty"` // ID giảng viên thực hành
}

type UpdateClassRes struct {
	ClassID              int32     `json:"class_id"`               // ID của lớp
	SemesterID           int32     `json:"semester_id"`            // ID của học kỳ
	CourseID             int32     `json:"course_id"`              // ID của học phần
	ClassSemester        string    `json:"class_semester"`         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string    `json:"group_class"`            // Nhóm lớp (nếu có)
	RoomID               int32    `json:"room_id,omitempty" swaggertype:"integer"`    // ID phòng học lý thuyết
	Language             string   `json:"language"`               // Ngôn ngữ giảng dạy
	TheoryLecturer       string   `json:"theory_lecturer,omitempty"`                  // Tên giảng viên lý thuyết
	PracticeLecturer     string   `json:"practice_lecturer,omitempty"`                // Tên giảng viên thực hành
	PracticeRoomID       int32    `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       int32    `json:"theory_capacity"`        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32    `json:"practice_capacity"`      // Sức chứa lớp thực hành
	TheoryInstructorID   string    `json:"theory_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên lý thuyết
	PracticeInstructorID string    `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	CreatedAt            time.Time `json:"created_at" swaggertype:"string" format:"date-time"`
	UpdatedAt            time.Time `json:"updated_at" swaggertype:"string" format:"date-time"`
}

type GetClassRes struct {
	ClassID              int32                `json:"class_id"`               // ID của lớp
	SemesterID           int32                `json:"semester_id"`            // ID của học kỳ
	CourseID             int32                `json:"course_id"`              // ID của học phần
	ClassSemester        string               `json:"class_semester"`         // Học kỳ của lớp (VD: "2025-1")
	GroupClass           string               `json:"group_class"`            // Nhóm lớp (nếu có)
	RoomID               int32                `json:"room_id,omitempty" swaggertype:"integer"`    // ID phòng học lý thuyết
	Language             string               `json:"language"`              // Ngôn ngữ giảng dạy
	TheoryLecturer       string               `json:"theory_lecturer,omitempty"`                  // Tên giảng viên lý thuyết
	PracticeLecturer     string               `json:"practice_lecturer,omitempty"`                // Tên giảng viên thực hành
	PracticeRoomID       int32                `json:"practice_room_id,omitempty" swaggertype:"integer"` // ID phòng thực hành
	TheoryCapacity       int32                `json:"theory_capacity"`        // Sức chứa lớp lý thuyết
	PracticeCapacity     int32                `json:"practice_capacity"`      // Sức chứa lớp thực hành
	TheoryInstructorID   string               `json:"theory_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên lý thuyết
	PracticeInstructorID string               `json:"practice_instructor_id,omitempty" swaggertype:"integer"` // ID giảng viên thực hành
	CreatedAt            time.Time            `json:"created_at" swaggertype:"string" format:"date-time"`
	UpdatedAt            time.Time            `json:"updated_at" swaggertype:"string" format:"date-time"`
	Schedules            []GetScheduleRes     `json:"schedules,omitempty"`   // Lịch học của lớp
}

type DeleteClassReq struct {
	ClassID int32 `json:"class_id" validate:"required"` // ID của lớp cần xóa
}

type ClassDetailsRes struct {
	ClassId              int32   `json:"class_id"`
	SubjectCode          string  `json:"subject_code"`
	SubjectName          string  `json:"subject_name"`
	SubjectId            string  `json:"subject_id"`
	Language             string  `json:"language"`
	GroupClass          string  `json:"group_class"`
	TheoryLecturer       string `json:"theory_lecturer"`
	PracticeGroup        string  `json:"practice_group"`
	PracticeLecturer     string `json:"practice_lecturer"`
	TheoryCapacity       int32   `json:"theory_capacity"`
	PracticeCapacity     int32   `json:"practice_capacity"`
	CurrentEnrollment    int32   `json:"current_enrollment"`
	DayOfWeek            string  `json:"day_of_week"`
	TimeSlot             string  `json:"time_slot"`
	Room                 string  `json:"room"`
	Campus               string  `json:"campus"`
	PracticeRoom         string  `json:"practice_room"`
	StudyWeek            string  `json:"study_week"`
	TheoryInstructorID   string  `json:"theory_instructor_id"`
	PracticeInstructorID string  `json:"practice_instructor_id"`
}

type MessageRes struct {
	Message string `json:"message"`
}

type ClassFactRes struct {
	ClassID           int32  `json:"class_id"`
	ClassEnrollment int32  `json:"class_enrollment"`
	TheoryCapacity    int32  `json:"theory_capacity"`
	PracticeCapacity  int32  `json:"practice_capacity"`
	Version 		int32  `json:"version"`
	SubjectID 	   string `json:"subject_id"`
	SubjectCredits  int16  `json:"subject_credits"`
	SubjectLevel	int16  `json:"subject_level"`
}