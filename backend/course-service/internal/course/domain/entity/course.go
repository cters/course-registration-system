package entity

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/valueobject"
)

type Course struct {
	CourseID          int32
	SubjectID         string
	CourseSemester    string
}

// FullCourseInfo là read-model tổng hợp; giữ nguyên để tránh phá vỡ các chỗ đang dùng.
type FullCourseInfo struct {
	CourseID                              int32
	SubjectID                             string
	CourseSemester                        string
	SubjectTitle                          string
	SubjectCredit                         int32
	SubjectGraduationType                 string
	SubjectRequiredAccumulatedCreditRatio float64
	SubjectForeignLanguageRequired        bool
	SubjectNote                           string
	SubjectLevel 						int32
}

// NewCourse gom các rule tạo Course ở domain layer.
func NewCourse(subjectID string, semester valueobject.Semester) (*Course, error) {
	if subjectID == "" {
		return nil, fmt.Errorf("subjectID is required")
	}
	return &Course{
		SubjectID:         subjectID,
		CourseSemester:    semester.String(),
	}, nil
}