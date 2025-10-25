package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type ClassRepository interface {
	// Create a new class
	CreateClass(ctx context.Context, class *entity.Class) (*dto.CreateClassRes, error)

	// List all classes
	ListClasses(ctx context.Context) ([]*entity.Class, error)

	// Get Class by ID
	GetClassById(ctx context.Context, classID int32) (*dto.GetClassRes, error)

	// Get all classes by semester
	GetClassesBySemester(ctx context.Context, semesterID int32) ([]*entity.Class, error)

	// Update instructor for a class
	UpdateClass(ctx context.Context, class *entity.Class) (*dto.UpdateClassRes, error)

	// Delete a class
	DeleteClass(ctx context.Context, classID int32) error

	// List classes in a course
	GetClassesByCourse(ctx context.Context, courseID int32) ([]*entity.Class, error)

	// Get all classes in a given room
	// GetClassesByRoom(ctx context.Context, roomID int32) ([]*entity.Class, error)

	// Count classes grouped by semester
	// CountClassesBySemester(ctx context.Context) ([]*entity.SemesterClassCount, error)

	// Get class with course details (JOIN course)
	// GetClassWithCourseDetails(ctx context.Context) ([]*entity.ClassWithCourse, error)

	// Get detailed class information for registration service
	GetClassDetails(ctx context.Context, classID int32) (*dto.ClassDetailsRes, error)
}
