package entity

import "time"

type Semester struct {
	SemesterID   int32
	SemesterCode string
	SemesterName string
	StartDate time.Time
	EndDate time.Time
	IsActive	 bool
	CreatedAt time.Time
	UpdatedAt time.Time
}