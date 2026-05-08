package dto

type GetScheduleByClassIDsReq struct {
	ClassIDs []int32
}

type GetScheduleRes struct {
	ScheduleID   int32  `json:"schedule_id"`
	ClassID      int32  `json:"class_id"`
	SubjectID    string `json:"subject_id"`
	ClassGroup   string `json:"class_group"`
	DayOfWeek    int16  `json:"day_of_week"`
	PeriodStart  int16  `json:"period_start"`
	PeriodEnd    int16  `json:"period_end"`
	RoomID       int32  `json:"room_id"`
	Campus       string `json:"campus"`
	Weeks        string `json:"weeks"`
	RoomName     string `json:"room_name"`
	RoomBuilding string `json:"room_building"`
	SubjectTitle string `json:"subject_title"`
	// WeeksMask is internal for gRPC communication, not exposed in HTTP API
	WeeksMask int64 `json:"-"`
}

type GetSchedulesRes struct {
	Schedules []GetScheduleRes
}
