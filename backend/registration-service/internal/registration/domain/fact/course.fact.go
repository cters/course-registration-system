package fact

type CourseFact struct {
	Credits 	 int32
	CourseLevel int32
	CourseRelationType string // e.g. "PREREQUISITE", "COREQUISITE", "RECOMMENDATION",...
}