package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
)

type classRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// GetClassById implements repository.ClassRepository.
func (cr *classRepository) GetClassById(ctx context.Context, classID int32) (*dto.GetClassRes, error) {
	out, err := cr.queries.GetClassByID(ctx, classID)
	if err != nil {
		return nil, fmt.Errorf("failed to get class by id: %w", err)
	}

	return &dto.GetClassRes{
		ClassID:       out.ClassID,
		SemesterID:    out.SemesterID,
		CourseID:      out.CourseID,
		ClassSemester: out.ClassSemester,
		GroupClass:    out.GroupClass,
		InstructorID:  utils.NullInt64ToPtr(out.InstructorID),
		RoomID:        utils.NullInt32ToPtr(out.RoomID),
		CreatedAt:     utils.NullTimeToPtr(out.CreatedAt),
		UpdatedAt:     utils.NullTimeToPtr(out.UpdatedAt),
	}, nil
}

// CreateClass implements repository.ClassRepository.
func (cr *classRepository) CreateClass(ctx context.Context, class *entity.Class) (*dto.CreateClassRes, error) {
	if class == nil {
		return nil, fmt.Errorf("class cannot be nil")
	}

	out, err := cr.queries.CreateClass(ctx, sqlc.CreateClassParams{
		SemesterID:    class.SemesterID,
		CourseID:      class.CourseID,
		ClassSemester: class.ClassSemester,
		GroupClass:    class.GroupClass,
		InstructorID:  class.InstructorID,
		RoomID:        class.RoomID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create course: %w", err)
	}

	return &dto.CreateClassRes{
		ClassID:       out.ClassID,
		SemesterID:    out.SemesterID,
		CourseID:      out.CourseID,
		ClassSemester: out.ClassSemester,
		GroupClass:    out.GroupClass,
		InstructorID:  utils.NullInt64ToPtr(out.InstructorID),
		RoomID:        utils.NullInt32ToPtr(out.RoomID),
	}, nil
}

// DeleteClass implements repository.ClassRepository.
func (cr *classRepository) DeleteClass(ctx context.Context, classID int32) error {
	if err := cr.queries.DeleteClass(ctx, classID); err != nil {
		return fmt.Errorf("failed to delete class: %w", err)
	}
	return nil
}

// GetClassesBySemester implements repository.ClassRepository.
func (cr *classRepository) GetClassesBySemester(ctx context.Context, semesterID int32) ([]*entity.Class, error) {
	results, err := cr.queries.GetClassesBySemester(ctx, semesterID)
	if err != nil {
		return nil, fmt.Errorf("failed to get classes by semester: %w", err)
	}

	// Preallocate slice with exact length then append so that first indices are null lmao
	classes := make([]*entity.Class, len(results))
	for _, r := range results {
		classes = append(classes, &entity.Class{
			ClassID:       r.ClassID,
			SemesterID:    r.SemesterID,
			CourseID:      r.CourseID,
			ClassSemester: r.ClassSemester,
			GroupClass:    r.GroupClass,
			InstructorID:  r.InstructorID,
			RoomID:        r.RoomID,
		})
	}
	return classes, nil
}

func (cr *classRepository) GetClassesByCourse(ctx context.Context, courseID int32) ([]*entity.Class, error) {
	results, err := cr.queries.GetClassesByCourse(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get classes by semester: %w", err)
	}

	classes := make([]*entity.Class, len(results))
	for i, r := range results {
		classes[i] = &entity.Class{
			ClassID:       r.ClassID,
			SemesterID:    r.SemesterID,
			CourseID:      r.CourseID,
			ClassSemester: r.ClassSemester,
			GroupClass:    r.GroupClass,
			InstructorID:  r.InstructorID,
			RoomID:        r.RoomID,
		}
	}
	return classes, nil
}

// ListClasses implements repository.ClassRepository.
func (cr *classRepository) ListClasses(ctx context.Context) ([]*entity.Class, error) {
	rows, err := cr.queries.ListClasses(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list classes: %w", err)
	}

	classes := make([]*entity.Class, 0, len(rows))
	for _, r := range rows {
		classes = append(classes, &entity.Class{
			ClassID:       r.ClassID,
			SemesterID:    r.SemesterID,
			CourseID:      r.CourseID,
			ClassSemester: r.ClassSemester,
			GroupClass:    r.GroupClass,
			InstructorID:  r.InstructorID,
			RoomID:        r.RoomID,
		})
	}
	return classes, nil
}

// UpdateInstructor implements repository.ClassRepository.
func (cr *classRepository) UpdateClass(ctx context.Context, class *entity.Class) (*dto.UpdateClassRes, error) {
	result, err := cr.queries.UpdateClass(ctx, sqlc.UpdateClassParams{
		ClassID:       class.ClassID,
		SemesterID:    class.SemesterID,
		CourseID:      class.CourseID,
		ClassSemester: class.ClassSemester,
		GroupClass:    class.GroupClass,
		InstructorID:  class.InstructorID,
		RoomID:        class.RoomID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update instructor for class %d: %w", class.ClassID, err)
	}

	return &dto.UpdateClassRes{
		ClassID:       result.ClassID,
		SemesterID:    result.SemesterID,
		CourseID:      result.CourseID,
		ClassSemester: result.ClassSemester,
		GroupClass:    result.GroupClass,
		InstructorID:  utils.NullInt64ToPtr(result.InstructorID),
		RoomID:        utils.NullInt32ToPtr(result.RoomID),
		CreatedAt:     utils.NullTimeToPtr(result.CreatedAt),
		UpdatedAt:     utils.NullTimeToPtr(result.UpdatedAt),
	}, nil
}

func NewClassRepository(db *sql.DB) repository.ClassRepository {
	return &classRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}
