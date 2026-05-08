package dto

import "database/sql"

type Subject struct {
	SubjectID     string         `json:"subject_id"`
	SubjectTitle  string         `json:"subject_title"`
	SubjectCredit int16          `json:"subject_credit"`
	SubjectNote   sql.NullString `json:"subject_note"`
}
