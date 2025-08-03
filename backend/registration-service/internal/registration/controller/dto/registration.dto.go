package dto

type RegisterCourseReq struct {
	CourseId   int32  `json:"course_id" validate:"required"`
	CourseTerm string `json:"course_term" validate:"required"`
}

type RegistrationRes struct {
	RegistrationID     int32  `json:"registration_id"`
	StudentID          int32  `json:"student_id"`
	CourseID           int32  `json:"course_id"`
	RegistrationStatus string `json:"registration_status"`
	RegistrationDate   string `json:"registration_date"`
}

type ChangeCourseReq struct {
	NewCourseID int32 `json:"new_course_id" validate:"required"`
}

type RegistrationEvent struct {
	RegistrationID     int32  `json:"registration_id"`
	RegistrationStatus string `json:"status"`
}
