package entity

type Course struct {
	CourseID          int32
	SubjectID         string
	CourseTerm        string
	CourseMaxSlot     int16
	CourseCurrentSlot int16
}