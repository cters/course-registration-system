package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

// ClassRepository defines the contract for class persistence operations
// NOTE: Returns domain entities (not DTOs) - DTOs are only used at controller layer
// This follows DDD principles: domain layer should not depend on presentation layer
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

	// Get class with full details
	// For registration service, returns complete class information
	GetClassWithDetails(ctx context.Context, classID int32) (*entity.ClassDetails, error)

	UpdateClassAddOneEnrollment(ctx context.Context, classID int32) (*entity.Class, error)

	GetClassFact(ctx context.Context, classID int32) (*entity.ClassFact, error)

	// Uncommented methods - implement as needed
	// GetClassesByRoom(ctx context.Context, roomID int32) ([]*entity.Class, error)
	// CountClassesBySemester(ctx context.Context) ([]*entity.SemesterClassCount, error)
	// GetClassWithCourseDetails(ctx context.Context) ([]*entity.ClassWithCourse, error)
}
