package entity

import "time"

type StudentCourseTerm struct {
	ID               int       `db:"id"`
	StudentID        string    `db:"student_id"`
	CourseID         int       `db:"course_id"`
	SubjectID        string    `db:"subject_id"`
	ClassID          int       `db:"class_id"`
	SemesterID       int       `db:"semester_id"`
	RegistrationDate time.Time `db:"registration_date"`
	Grade            *float64  `db:"grade"`
	Status           string    `db:"status"` // completed, failed
	CreditsEarned    *float64  `db:"credits_earned"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
}
