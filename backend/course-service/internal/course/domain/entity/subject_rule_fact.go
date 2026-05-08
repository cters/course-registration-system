package entity

type SubjectRuleFact struct {
	SubjectID             string
	SubjectTitle          string
	SubjectCredit         int32
	SubjectGraduationType string
	SubjectType           string
	SubjectLevel          int32
	RequiredCreditRatio   float64
	RequireForeignLang    bool
	RequiredPrerequisites []string
	RequiredCorequisites  []string
}
