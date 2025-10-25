package entity

import (
	"database/sql"
	"time"
)

type Class struct {
	ClassID              int32          `json:"class_id"`               // Primary key
	SemesterID           int32          `json:"semester_id"`            // Foreign key to semester
	CourseID             int32          `json:"course_id"`              // Foreign key to course
	ClassSemester        string         `json:"class_semester"`         // Class semester (e.g., "2023A")
	GroupClass           string         `json:"group_class"`            // Optional group class
	RoomID               sql.NullInt32  `json:"room_id"`                // Foreign key to room
	Language             *string        `json:"language"`               // Language of instruction
	TheoryLecturer       sql.NullString `json:"theory_lecturer"`        // Theory lecturer name
	PracticeLecturer     sql.NullString `json:"practice_lecturer"`      // Practice lecturer name
	PracticeRoomID       sql.NullInt32  `json:"practice_room_id"`       // Foreign key to practice room
	TheoryCapacity       *int32         `json:"theory_capacity"`        // Theory class capacity
	PracticeCapacity     *int32         `json:"practice_capacity"`      // Practice class capacity
	TheoryInstructorID   sql.NullString `json:"theory_instructor_id"`   // Foreign key to theory instructor
	PracticeInstructorID sql.NullString `json:"practice_instructor_id"` // Foreign key to practice instructor
	CreatedAt            *time.Time     `json:"created_at"`             // Creation timestamp
	UpdatedAt            *time.Time     `json:"updated_at"`             // Last update timestamp
}