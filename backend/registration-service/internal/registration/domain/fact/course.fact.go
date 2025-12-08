package fact

type CourseFact struct {
	CourseID       int32  
	CourseCode    string
	CourseName   string
	Credits 	 int32
	CourseType  string	// BAT_BUOC, TU_CHON, TOT_NGHIEP
	CourseLevel int32
}