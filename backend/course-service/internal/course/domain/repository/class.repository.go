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

	// Get class with full details
	GetClassWithDetails(ctx context.Context, classID int32) (*entity.ClassDetails, error)

	UpdateClassAddOneEnrollment(ctx context.Context, classID int32) (int64, error)

	UpdateClassRemoveOneEnrollment(ctx context.Context, classID int32) (int64, error)

	GetClassFact(ctx context.Context, classID int32) (*entity.ClassFact, error)

}
