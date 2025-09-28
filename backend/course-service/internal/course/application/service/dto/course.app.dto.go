package dto

type CreateCourseAppDTO struct {
	CourseID          int32  `json:"course_id"`
	SubjectID         string `json:"subject_id"`
	CourseSemester       string `json:"course_semester"`
	CourseMaxSlot     int16  `json:"course_max_slot"`
	CourseCurrentSlot int16  `json:"course_current_slot"`
}