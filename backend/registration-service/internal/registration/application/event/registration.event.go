package event

type RegistrationEvent struct {
	// RegistrationID     int64  `json:"registration_id"`
	CourseID           int32  `json:"course_id"`
	RegistrationStatus string `json:"status"`
	Error              string `json:"error,omitempty"`
}
