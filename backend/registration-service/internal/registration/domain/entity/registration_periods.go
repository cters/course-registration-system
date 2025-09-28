package entity

import "time"

type RegistrationPeriods struct {
	PeriodID   int32
	SemesterID int32
	PeriodName string
	PeriodDescription string
	StartDate time.Time 
	EndDate time.Time
	IsActive   bool
}