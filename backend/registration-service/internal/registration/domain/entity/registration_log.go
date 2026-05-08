package entity

import "time"

type RegistrationLog struct {
	LogID          int32     
	RegistrationID int32      
	Action         string    
	CreatedAt      time.Time
}