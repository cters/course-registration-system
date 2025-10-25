package entity

import "time"

type Registration struct {
	RegistrationID     	int32
	ClassID           	int32
	StudentID   	    string
	PeriodID        	int32 
	CourseID 			int32
	GroupClass 			string
	RegistrationDate   	time.Time
	RegistrationStatus 	string
}

type RegistrationStatus string

const (
	StatusPending  RegistrationStatus = "PENDING"
	StatusApproved RegistrationStatus = "APPROVED"
	StatusRejected RegistrationStatus = "REJECTED"
)
