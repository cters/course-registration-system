package dto

type GetScheduleByClassIDsReq struct {
	ClassIDs []int32
}

type GetScheduleRes struct {
	ScheduleID int32
	ClassID   int32
	SubjectID string
	ClassGroup string
	DayOfWeek int16 
	PeriodStart int16
	PeriodEnd   int16
	RoomID   int32
	Campus string
	Weeks   string
	RoomName string
	RoomBuilding string
	SubjectTitle string
}

type GetSchedulesRes struct {
	Schedules []GetScheduleRes
}