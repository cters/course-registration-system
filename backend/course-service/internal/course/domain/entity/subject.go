package entity

type Subject struct {
	SubjectID                             string  `json:"subject_id"`
	SubjectTitle                          string  `json:"subject_title"`
	SubjectCredit                         int16   `json:"subject_credit"`
	SubjectGraduationType                 string  `json:"subject_graduation_type"`
	SubjectRequiredAccumulatedCreditRatio float64 `json:"subject_required_accumulated_credit_ratio"`
	SubjectForeignLanguageRequired        bool    `json:"subject_foreign_language_required"`
	SubjectNote                           string  `json:"subject_note"`
}
