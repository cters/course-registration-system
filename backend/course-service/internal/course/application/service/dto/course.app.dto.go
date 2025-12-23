package dto

// Application-layer DTOs used between use cases and adapters.

type CreateCourseAppDTO struct {
	CourseID          int32
	SubjectID         string
	SemesterID    int32
}

type Course struct {
	CourseID          int32
	SubjectID         string
	SemesterID   		int32 
}

type SearchCoursesBySubjectCodeAppDTO struct {
	CourseID      int32
	SemesterID int32
	SubjectID     string
	SubjectTitle  string
	SubjectCredit int32
}

type SearchCoursesBySubjectCodeAppDTOs []SearchCoursesBySubjectCodeAppDTO

type Courses []Course

type FullCourseInfo struct {
	CourseID                              int32
	SubjectID                             string
	SemesterID                        int32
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
