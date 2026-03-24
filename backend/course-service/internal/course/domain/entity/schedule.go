package entity

type Schedule struct {
	ScheduleID   int32
	ClassID      int32
	SubjectID    string
	ClassGroup   string
	DayOfWeek    int16
	PeriodStart  int16
	PeriodEnd    int16
	RoomID       int32
	Campus       string
	Weeks        string
	WeeksMask    int64 // Bitmask: bit (week-1) = 1 if schedule occurs in that week
	RoomName     string
	RoomBuilding string
	SubjectTitle string
}
