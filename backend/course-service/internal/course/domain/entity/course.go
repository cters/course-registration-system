package entity

import (
	"fmt"
)

type Course struct {
	CourseID          int32
	SubjectID         string
	SemesterID    int32
}

type CourseWithSubject struct {
	CourseID      int32
	SubjectID     string
	SemesterID int32 
	SubjectTitle      string
	SubjectCredit     int32
}

// FullCourseInfo là read-model tổng hợp; giữ nguyên để tránh phá vỡ các chỗ đang dùng.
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

// NewCourse gom các rule tạo Course ở domain layer.
func NewCourse(subjectID string, semesterID int32) (*Course, error) {
	if subjectID == "" {
		return nil, fmt.Errorf("subjectID is required")
	}
	return &Course{
		SubjectID:         subjectID,
		SemesterID:    semesterID,
	}, nil
}