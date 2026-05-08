package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type ClassRepository interface {
	// Create a new class
	CreateClass(ctx context.Context, class *entity.Class) (*entity.Class, error)

	// List all classes
	ListClasses(ctx context.Context) ([]*entity.Class, error)

	// Get class by ID
	GetClassById(ctx context.Context, classID int32) (*entity.Class, error)

	// Get all classes by semester
	GetClassesBySemester(ctx context.Context, semesterID int32) ([]*entity.Class, error)

	// Update class
	UpdateClass(ctx context.Context, class *entity.Class) (*entity.Class, error)

	// Delete a class
	DeleteClass(ctx context.Context, classID int32) error

	// Get classes by course
	GetClassesByCourse(ctx context.Context, courseID int32) ([]*entity.Class, error)

	// Get classes with schedules in one optimized JOIN query
	GetClassesWithSchedulesByCourse(ctx context.Context, courseID int32) ([]*entity.ClassWithSchedules, error)

	// Get class with full details
	GetClassWithDetails(ctx context.Context, classID int32) (*entity.ClassDetails, error)

	GetClassFact(ctx context.Context, classID int32) (*entity.ClassFact, error)

	// GetSubjectsBitmaskByClassIDs returns the combined bitmask of subjects from given class IDs
	// Used for computing RegisteringSubjectsMask in prerequisite checking
	GetSubjectsBitmaskByClassIDs(ctx context.Context, classIDs []int32) (*SubjectsMaskResult, error)
}

// SubjectsMaskResult contains the computed subjects bitmask from class IDs
type SubjectsMaskResult struct {
	SubjectsMask []uint64
	SubjectIDs   []string
}
