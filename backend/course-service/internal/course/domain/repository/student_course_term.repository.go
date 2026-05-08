package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type StudentCourseTermRepository interface {
	// Create creates a new student course term record
	Create(ctx context.Context, sct *entity.StudentCourseTerm) error

	// FindByID finds a record by ID
	FindByID(ctx context.Context, id int) (*entity.StudentCourseTerm, error)

	// FindByStudentAndCourseInSemester finds records for a student in a specific semester
	FindByStudentAndCourseInSemester(ctx context.Context, studentID string, courseID int, semesterID int) (*entity.StudentCourseTerm, error)

	// FindByStudentInSemester finds all courses taken by a student in a semester
	FindByStudentInSemester(ctx context.Context, studentID string, semesterID int) ([]*entity.StudentCourseTerm, error)

	// FindByStudentID finds all course history of a student
	FindByStudentID(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error)

	// FindByCourseID finds all students who took a course
	FindByCourseID(ctx context.Context, courseID int) ([]*entity.StudentCourseTerm, error)

	// FindByStudentStatusAndGrade finds courses completed with passing grade (>= 3.0)
	FindByStudentStatusAndGrade(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error)

	// Update updates an existing record
	Update(ctx context.Context, sct *entity.StudentCourseTerm) error

	// Delete deletes a record
	Delete(ctx context.Context, id int) error

	// CheckIfStudentTakeCourse checks if student has taken a course
	CheckIfStudentTakeCourse(ctx context.Context, studentID string, courseID int) (bool, error)

	// FindStudentCourseHistory finds all semesters where student took a specific course
	FindStudentCourseHistory(ctx context.Context, studentID string, courseID int) ([]*entity.StudentCourseTerm, error)

	// CheckIfStudentTakesSubject checks if student has taken a specific subject
	CheckIfStudentTakesSubject(ctx context.Context, studentID string, subjectID string) (bool, error)

	// FindBySubjectID finds all students who took a specific subject
	FindBySubjectID(ctx context.Context, subjectID string) ([]*entity.StudentCourseTerm, error)

	// GetStudentTotalCreditsEarned calculates total credits a student has earned
	GetStudentTotalCreditsEarned(ctx context.Context, studentID string) (float64, error)

	// HasStudentPassedSubject checks if student has passed a specific subject
	HasStudentPassedSubject(ctx context.Context, studentID string, subjectID string) (bool, error)

	// GetStudentPassedSubjectsWithBitmaskIndex returns all passed subjects with their bitmask indices
	// Used for O(1) prerequisite checking via bitmasks
	GetStudentPassedSubjectsWithBitmaskIndex(ctx context.Context, studentID string) ([]PassedSubjectInfo, error)
}

// PassedSubjectInfo contains subject info for bitmask calculation
type PassedSubjectInfo struct {
	SubjectID    string
	BitmaskIndex int16 // assigned index for dynamic bitmask
	Credits      float64
}

// SubjectBitmaskInfo contains subject bitmask info for a class
type SubjectBitmaskInfo struct {
	ClassID      int32
	SubjectID    string
	BitmaskIndex int16
}
