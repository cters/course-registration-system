package entity

import (
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
)

type Registration struct {
	RegistrationID     int32
	ClassID            int32
	StudentID          string
	PeriodID           int32
	CourseID           int32
	GroupClass         string
	RegistrationDate   time.Time
	RegistrationStatus valueobject.RegistrationStatus
	SemesterID 	 	   int32
	SubjectCredits     int32  // Snapshot of Subject.subject_credit at enrollment time
	SubjectID          string // Denormalized for audit trail and credit aggregation
	Version            int32  // Optimistic lock version for ChangeClass operations
}

// Helpers to work with status in a type-safe way.

func (r *Registration) Status() valueobject.RegistrationStatus {
	return r.RegistrationStatus
}

func (r *Registration) SetStatus(s valueobject.RegistrationStatus) {
	r.RegistrationStatus = s
}
