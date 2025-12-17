package entity

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/valueobject"
)

type Course struct {
	CourseID          int32
	SubjectID         string
	CourseSemester    string
	CourseMaxSlot     int16
	CourseCurrentSlot int16
}

// FullCourseInfo là read-model tổng hợp; giữ nguyên để tránh phá vỡ các chỗ đang dùng.
type FullCourseInfo struct {
	CourseID                              int32
	SubjectID                             string
	CourseSemester                        string
	CourseMaxSlot                         int32
	CourseCurrentSlot                     int32
	SubjectTitle                          string
	SubjectCredit                         int32
	SubjectGraduationType                 string
	SubjectRequiredAccumulatedCreditRatio float64
	SubjectForeignLanguageRequired        bool
	SubjectNote                           string
	SubjectLevel 						int32
}

// NewCourse gom các rule tạo Course ở domain layer.
func NewCourse(subjectID string, semester valueobject.Semester, capacity valueobject.Capacity) (*Course, error) {
	if subjectID == "" {
		return nil, fmt.Errorf("subjectID is required")
	}
	return &Course{
		SubjectID:         subjectID,
		CourseSemester:    semester.String(),
		CourseMaxSlot:     capacity.Max(),
		CourseCurrentSlot: capacity.Current(),
	}, nil
}

// Capacity trả về value object Capacity để có thể áp dụng các rule domain.
func (c *Course) Capacity() (valueobject.Capacity, error) {
	return valueobject.NewCapacity(c.CourseMaxSlot, c.CourseCurrentSlot)
}

// IsFull cho biết course đã đầy slot hay chưa.
func (c *Course) IsFull() bool {
	capacity, err := c.Capacity()
	if err != nil {
		// Nếu dữ liệu đang không nhất quán, coi như "full" để an toàn.
		return true
	}
	return capacity.IsFull()
}

// EnrollOne áp dụng rule tăng số lượng sinh viên.
func (c *Course) EnrollOne() error {
	capacity, err := c.Capacity()
	if err != nil {
		return err
	}
	updated, err := capacity.Enroll()
	if err != nil {
		return err
	}
	c.CourseCurrentSlot = updated.Current()
	return nil
}

// WithdrawOne áp dụng rule giảm số lượng sinh viên.
func (c *Course) WithdrawOne() error {
	capacity, err := c.Capacity()
	if err != nil {
		return err
	}
	updated, err := capacity.Withdraw()
	if err != nil {
		return err
	}
	c.CourseCurrentSlot = updated.Current()
	return nil
}
