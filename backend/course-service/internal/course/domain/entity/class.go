package entity

import (
	"time"
)

type Class struct {
	ClassID              int32     `json:"class_id"`               // Primary key
	SemesterID           int32     `json:"semester_id"`            // Foreign key to semester
	CourseID             int32     `json:"course_id"`              // Foreign key to course
	SubjectID            string    `json:"subject_id"`             // Foreign key to subject
	ClassSemester        string    `json:"class_semester"`         // Class semester (e.g., "2023A")
	GroupClass           string    `json:"group_class"`            // Optional group class
	RoomID               int32     `json:"room_id"`                // Foreign key to room (default: 0)
	Language             string    `json:"language"`               // Language of instruction (default: "Vietnamese")
	ClassEnrollment      int32     `json:"class_enrollment"`       // Current enrollment count (default: 0)
	TheoryLecturer       string    `json:"theory_lecturer"`        // Theory lecturer name (default: "")
	PracticeLecturer     string    `json:"practice_lecturer"`      // Practice lecturer name (default: "")
	PracticeRoomID       int32     `json:"practice_room_id"`       // Foreign key to practice room (default: 0)
	TheoryCapacity       int32     `json:"theory_capacity"`        // Theory class capacity (default: 50)
	PracticeCapacity     int32     `json:"practice_capacity"`      // Practice class capacity (default: 30)
	TheoryInstructorID   string    `json:"theory_instructor_id"`   // Foreign key to theory instructor (default: "")
	PracticeInstructorID string    `json:"practice_instructor_id"` // Foreign key to practice instructor (default: "")
	Version              int32     `json:"version"`                // Version for optimistic locking (default: 0)
	CreatedAt            time.Time `json:"created_at"`             // Creation timestamp (default: time.Now())
	UpdatedAt            time.Time `json:"updated_at"`             // Last update timestamp (default: time.Now())
}

type ClassDetails struct {
	ClassID              int32     `json:"class_id"`               // Primary key
	SemesterID           int32     `json:"semester_id"`            // Foreign key to semester
	CourseID             int32     `json:"course_id"`              // Foreign key to course
	SubjectID            string    `json:"subject_id"`             // Foreign key to subject
	SubjectName 		string    `json:"subject_name"`           // Subject name
	SubjectCredits      int32     `json:"subject_credits"`        // Subject credits
	ClassSemester        string    `json:"class_semester"`         // Class semester (e.g., "2023A")
	GroupClass           string    `json:"group_class"`            // Optional group class
	RoomID               int32     `json:"room_id"`                // Foreign key to room (default: 0)
	Language             string    `json:"language"`               // Language of instruction (default: "Vietnamese")
	ClassEnrollment      int32     `json:"class_enrollment"`       // Current enrollment count (default: 0)
	TheoryLecturer       string    `json:"theory_lecturer"`        // Theory lecturer name (default: "")
	PracticeLecturer     string    `json:"practice_lecturer"`      // Practice lecturer name (default: "")
	PracticeRoomID       int32     `json:"practice_room_id"`       // Foreign key to practice room (default: 0)
	TheoryCapacity       int32     `json:"theory_capacity"`        // Theory class capacity (default: 50)
	PracticeCapacity     int32     `json:"practice_capacity"`      // Practice class capacity (default: 30)
	TheoryInstructorID   string    `json:"theory_instructor_id"`   // Foreign key to theory instructor (default: "")
	PracticeInstructorID string    `json:"practice_instructor_id"` // Foreign key to practice instructor (default: "")
	Version              int32     `json:"version"`                // Version for optimistic locking (default: 0)
	CreatedAt            time.Time `json:"created_at"`             // Creation timestamp (default: time.Now())
	UpdatedAt            time.Time `json:"updated_at"`             // Last update timestamp (default: time.Now())
}

type ClassUpdate struct {
	ClassID              int32   `json:"class_id"`               // Primary key
	RoomID               *int32  `json:"room_id,omitempty"`      // Foreign key to room
	Language             *string `json:"language,omitempty"`     // Language of instruction
	TheoryLecturer       *string `json:"theory_lecturer,omitempty"`    // Theory lecturer name
	PracticeLecturer     *string `json:"practice_lecturer,omitempty"`  // Practice lecturer name
	PracticeRoomID       *int32  `json:"practice_room_id,omitempty"`   // Foreign key to practice room
	TheoryCapacity       *int32  `json:"theory_capacity,omitempty"`     // Theory class capacity
	PracticeCapacity     *int32  `json:"practice_capacity,omitempty"`   // Practice class capacity
	TheoryInstructorID   *string `json:"theory_instructor_id,omitempty"`   // Foreign key to theory instructor
	PracticeInstructorID *string `json:"practice_instructor_id,omitempty"` // Foreign key to practice instructor
}

type ClassFact struct {
	ClassID 	  int32 `json:"class_id"`
	ClassEnrollment int32 `json:"class_enrollment"`
	TheoryCapacity   int32 `json:"theory_capacity"`
	PracticeCapacity int32 `json:"practice_capacity"`
	Version 	   int32 `json:"version"`
	SubjectID    string `json:"subject_id"`
	SubjectCredits int16 `json:"subject_credits"`
	SubjectLevel  int16 `json:"subject_level"`
}