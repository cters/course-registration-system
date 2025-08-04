package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
)

type courseRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func (cr *courseRepository) CheckCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, courseTerm string) (bool, error) {
	count, err := cr.queries.CheckCourseBySubjectIdAndTerm(ctx, sqlc.CheckCourseBySubjectIdAndTermParams{
		SubjectID:  subjectID,
		CourseTerm: courseTerm,
	})
	if err != nil {
		return false, fmt.Errorf("failed to check course existence: %w", err)
	}
	return count > 0, nil
}

func (cr *courseRepository) CreateCourse(ctx context.Context, course *entity.Course) (int32, error) {
	if course == nil {
		return 0, fmt.Errorf("course cannot be nil")
	}

	id, err := cr.queries.AddCourse(ctx, sqlc.AddCourseParams{
		SubjectID:     course.SubjectID,
		CourseTerm:    course.CourseTerm,
		CourseMaxSlot: course.CourseMaxSlot,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to create course: %w", err)
	}

	return id, nil
}

func (cr *courseRepository) UpdateCourse(ctx context.Context, course *entity.Course) (*entity.Course, error) {
	if course == nil {
		return &entity.Course{}, fmt.Errorf("course cannot be nil")
	}

	result, err := cr.queries.UpdateCourseById(ctx, sqlc.UpdateCourseByIdParams{
		CourseID:          course.CourseID,
		SubjectID:         course.SubjectID,
		CourseTerm:        course.CourseTerm,
		CourseMaxSlot:     course.CourseMaxSlot,
		CourseCurrentSlot: course.CourseCurrentSlot,
	})
	if err != nil {
		return &entity.Course{}, fmt.Errorf("failed to update course: %w", err)
	}

	return &entity.Course{
		CourseID:          result.CourseID,
		SubjectID:         result.SubjectID,
		CourseTerm:        result.CourseTerm,
		CourseMaxSlot:     result.CourseMaxSlot,
		CourseCurrentSlot: result.CourseCurrentSlot,
	}, nil
}

func (cr *courseRepository) GetCourseById(ctx context.Context, courseId int32) (*entity.Course, error) {
	row, err := cr.queries.GetCourseById(ctx, courseId)
	if err != nil {
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	return &entity.Course{
		CourseID:          row.CourseID,
		SubjectID:         row.SubjectID,
		CourseTerm:        row.CourseTerm,
		CourseMaxSlot:     row.CourseMaxSlot,
		CourseCurrentSlot: row.CourseCurrentSlot,
	}, nil
}

func (cr *courseRepository) GetCourseBySubjectIdAndTerm(ctx context.Context, subjectId string, term string) ([]*entity.Course, error) {
	rows, err := cr.queries.GetCourseBySubjectIdAndTerm(ctx, sqlc.GetCourseBySubjectIdAndTermParams{
		SubjectID:  subjectId,
		CourseTerm: term,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get courses: %w", err)
	}

	var courses []*entity.Course
	for _, row := range rows {
		course := &entity.Course{
			CourseID:          row.CourseID,
			SubjectID:         row.SubjectID,
			CourseTerm:        row.CourseTerm,
			CourseMaxSlot:     row.CourseMaxSlot,
			CourseCurrentSlot: row.CourseCurrentSlot,
		}
		courses = append(courses, course)
	}

	return courses, nil
}

func (cr *courseRepository) DeleteCourse(ctx context.Context, courseId int32) error {
	_, err := cr.queries.DeleteCourseById(ctx, courseId)
	if err != nil {
		return fmt.Errorf("failed to delete course: %w", err)
	}
	return nil
}

func NewCourseRepository(db *sql.DB) repository.CourseRepository {
	return &courseRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}
