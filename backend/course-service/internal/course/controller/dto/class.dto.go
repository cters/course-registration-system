package dto

import (
	"time"
)

type CreateClassReq struct {
	SemesterID    int32  `json:"semester_id" validate:"required"`     // ID của học kỳ
	CourseID      int32  `json:"course_id" validate:"required"`       // ID của học phần
	ClassSemester string `json:"class_semester" validate:"required"`  // Học kỳ của lớp (VD: "2025-1")
	GroupClass    string `json:"group_class"`                         // Nhóm lớp (nếu có)
	InstructorID  *int64     `json:"instructor_id,omitempty" swaggertype:"integer"`
    RoomID        *int32     `json:"room_id,omitempty" swaggertype:"integer"`
}

type CreateClassRes struct {
	ClassID       int32  `json:"class_id"`        // ID của lớp
	SemesterID    int32  `json:"semester_id"`     // ID của học kỳ
	CourseID      int32  `json:"course_id"`       // ID của học phần
	ClassSemester string `json:"class_semester"`  // Học kỳ của lớp (VD: "2025-1")
	GroupClass    string `json:"group_class"`     // Nhóm lớp (nếu có)
	InstructorID  *int64     `json:"instructor_id,omitempty" swaggertype:"integer"`
    RoomID        *int32     `json:"room_id,omitempty" swaggertype:"integer"`
    CreatedAt     *time.Time `json:"created_at,omitempty" swaggertype:"string" format:"date-time"`
    UpdatedAt     *time.Time `json:"updated_at,omitempty" swaggertype:"string" format:"date-time"`
}

type UpdateClassReq struct {
	ClassID       int32  `json:"class_id" validate:"required"`        // ID của lớp cần cập nhật
	SemesterID    int32  `json:"semester_id" validate:"required"`     // ID của học kỳ
	CourseID      int32  `json:"course_id" validate:"required"`       // ID của học phần
	ClassSemester string `json:"class_semester" validate:"required"`  // Học kỳ của lớp (VD: "2025-1")
	GroupClass    string `json:"group_class"`                         // Nhóm lớp (nếu có)
	InstructorID  *int64     `json:"instructor_id,omitempty" swaggertype:"integer"`
    RoomID        *int32     `json:"room_id,omitempty" swaggertype:"integer"`
}

type UpdateClassRes struct {
	ClassID       int32  `json:"class_id"`        // ID của lớp
	SemesterID    int32  `json:"semester_id"`     // ID của học kỳ
	CourseID      int32  `json:"course_id"`       // ID của học phần
	ClassSemester string `json:"class_semester"`  // Học kỳ của lớp (VD: "2025-1")
	GroupClass    string `json:"group_class"`     // Nhóm lớp (nếu có)
	InstructorID  *int64     `json:"instructor_id,omitempty" swaggertype:"integer"`
    RoomID        *int32     `json:"room_id,omitempty" swaggertype:"integer"`
    CreatedAt     *time.Time `json:"created_at,omitempty" swaggertype:"string" format:"date-time"`
    UpdatedAt     *time.Time `json:"updated_at,omitempty" swaggertype:"string" format:"date-time"`
}

type GetClassRes struct {
	ClassID       int32  `json:"class_id"`        // ID của lớp
	SemesterID    int32  `json:"semester_id"`     // ID của học kỳ
	CourseID      int32  `json:"course_id"`       // ID của học phần
	ClassSemester string `json:"class_semester"`  // Học kỳ của lớp (VD: "2025-1")
	GroupClass    string `json:"group_class"`     // Nhóm lớp (nếu có)
	InstructorID  *int64     `json:"instructor_id,omitempty" swaggertype:"integer"`
    RoomID        *int32     `json:"room_id,omitempty" swaggertype:"integer"`
    CreatedAt     *time.Time `json:"created_at,omitempty" swaggertype:"string" format:"date-time"`
    UpdatedAt     *time.Time `json:"updated_at,omitempty" swaggertype:"string" format:"date-time"`
}

type DeleteClassReq struct {
	ClassID int32 `json:"class_id" validate:"required"` // ID của lớp cần xóa
}