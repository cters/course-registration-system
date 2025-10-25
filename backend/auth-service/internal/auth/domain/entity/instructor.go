package entity

import "time"

type Instructor struct {
	InstructorID           string    `json:"instructor_id"`
	InstructorDepartmentID int16     `json:"instructor_department_id"`
	InstructorHireDate     time.Time `json:"instructor_hire_date"`
	InstructorTitle        string    `json:"instructor_title"`
	UserID                 int32     `json:"user_id"`
	// User information
	InstructorName  string `json:"instructor_name"`
	InstructorEmail string `json:"instructor_email"`
}
