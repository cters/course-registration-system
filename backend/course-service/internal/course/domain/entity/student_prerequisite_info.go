package entity

type StudentPrerequisiteInfo struct {
	TotalCreditsEarned           float64
	HasTakenSubject              bool
	HasPassedSubject             bool
	PrerequisiteSubjects         []*PrerequisiteSubject
	CorequisiteSubjects          []*PrerequisiteSubject
	RecommendedSubjects          []*PrerequisiteSubject
}

type PrerequisiteSubject struct {
	SubjectID    string 
	SubjectCode   string
	SubjectName   string
	SubjectCredit float64
	SubjectType   string  // NORMAL, GRADUATION, INTERSHIP, THESIS
	HasTaken      bool
	HasPassed     bool
	Grade         *float64
}
