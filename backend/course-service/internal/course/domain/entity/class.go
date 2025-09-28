package entity

import "database/sql"

type Class struct {
	ClassID       int32  `json:"class_id"`        // Primary key
	SemesterID    int32   `json:"semester_id"`     // Foreign key to semester
	CourseID      int32   `json:"course_id"`       // Foreign key to course
	ClassSemester string `json:"class_semester"`  // Class semester (e.g., "2023A")
	GroupClass    string `json:"group_class"`     // Optional group class
	InstructorID  sql.NullInt64  `json:"instructor_id"`   // Foreign key to instructor
	RoomID        sql.NullInt32    `json:"room_id"`         // Foreign key to room
}