package entity

type Subject struct {
	SubjectID     string `json:"subject_id"`
	SubjectTitle  string `json:"subject_title"`
	SubjectCredit int16  `json:"subject_credit"`
	SubjectNote   string `json:"subject_note"`
}