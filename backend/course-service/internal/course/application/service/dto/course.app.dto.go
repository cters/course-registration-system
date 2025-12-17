package dto

// Application-layer DTOs used between use cases and adapters.

type CreateCourseAppDTO struct {
	CourseID          int32
	SubjectID         string
	CourseSemester    string
	CourseMaxSlot     int16
	CourseCurrentSlot int16
}

type Course struct {
	CourseID          int32
	SubjectID         string
	CourseSemester    string
	CourseMaxSlot     int16
	CourseCurrentSlot int16
}

type Courses []Course

type FullCourseInfo struct {
	CourseID                              int32
	SubjectID                             string
	CourseSemester                        string
	CourseMaxSlot                         int32
	CourseCurrentSlot                     int32
	SubjectTitle                          string
	SubjectCredit                         int32
	SubjectGraduationType                 string
	SubjectRequiredAccumulatedCreditRatio float64
	SubjectForeignLanguageRequired        bool
	SubjectNote                           string
	SubjectLevel 						int32
}

type Subject struct {
	SubjectID     string
	SubjectTitle  string
	SubjectCredit int32
	SubjectNote   string
}
