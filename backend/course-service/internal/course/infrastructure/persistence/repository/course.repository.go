package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
)

type courseRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// GetFullCourseInfoById implements repository.CourseRepository.
func (cr *courseRepository) GetFullCourseInfoById(ctx context.Context, courseId int32) (*entity.FullCourseInfo, error) {
	result, err := cr.readQueries.GetFullCourseInfoById(ctx, courseId)
	if err != nil {
		return nil, fmt.Errorf("failed to get full course info: %w", err)
	}
	return &entity.FullCourseInfo{
		CourseID:          result.CourseID,
		SubjectID:         result.SubjectID,
		CourseSemester:    fmt.Sprintf("%d", result.SemesterID), // Convert semester_id to string
		CourseMaxSlot:     int32(result.CourseMaxSlot),
		CourseCurrentSlot: int32(result.CourseCurrentSlot),
		SubjectTitle:      result.SubjectTitle,
		SubjectCredit:     int32(result.SubjectCredit),
		SubjectNote: func() string {
			if result.SubjectNote.Valid {
				return result.SubjectNote.String
			}
			return ""
		}(),
		SubjectLevel: int32(result.SubjectLevel),
	}, nil
}

func (cr *courseRepository) CheckCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, courseSemester string) (bool, error) {
	// Convert courseSemester string to int32
	semesterID, err := strconv.Atoi(courseSemester)
	if err != nil {
		return false, fmt.Errorf("invalid semester format: %w", err)
	}
	
	count, err := cr.readQueries.CheckCourseBySubjectIdAndTerm(ctx, sqlc.CheckCourseBySubjectIdAndTermParams{
		SubjectID:   subjectID,
		SemesterID:  int32(semesterID),
	})
	if err != nil {
		return false, fmt.Errorf("failed to check course existence: %w", err)
	}
	return count > 0, nil
}

func (cr *courseRepository) CreateCourse(ctx context.Context, course *entity.Course) (*entity.Course, error) {
	if course == nil {
		return nil, fmt.Errorf("course cannot be nil")
	}

	// Convert CourseSemester string to int32
	semesterID, err := strconv.Atoi(course.CourseSemester)
	if err != nil {
		return nil, fmt.Errorf("invalid semester format: %w", err)
	}

	result, err := cr.writeQueries.AddCourse(ctx, sqlc.AddCourseParams{
		SubjectID:         course.SubjectID,
		SemesterID:        int32(semesterID),
		CourseCurrentSlot: course.CourseCurrentSlot,
		CourseMaxSlot:     course.CourseMaxSlot,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create course: %w", err)
	}

	return &entity.Course{
		CourseID:          result.CourseID,
		SubjectID:         result.SubjectID,
		CourseSemester:    fmt.Sprintf("%d", result.SemesterID), // Convert back to string
		CourseMaxSlot:     result.CourseMaxSlot,
		CourseCurrentSlot: result.CourseCurrentSlot,
	}, nil
}

func (cr *courseRepository) UpdateCourse(ctx context.Context, course *entity.Course) (*entity.Course, error) {
	if course == nil {
		return &entity.Course{}, fmt.Errorf("course cannot be nil")
	}

	// Convert CourseSemester string to int32
	semesterID, err := strconv.Atoi(course.CourseSemester)
	if err != nil {
		return &entity.Course{}, fmt.Errorf("invalid semester format: %w", err)
	}

	result, err := cr.writeQueries.UpdateCourseById(ctx, sqlc.UpdateCourseByIdParams{
		CourseID:          course.CourseID,
		SubjectID:         course.SubjectID,
		SemesterID:        int32(semesterID),
		CourseMaxSlot:     course.CourseMaxSlot,
		CourseCurrentSlot: course.CourseCurrentSlot,
	})
	if err != nil {
		return &entity.Course{}, fmt.Errorf("failed to update course: %w", err)
	}

	return &entity.Course{
		CourseID:          result.CourseID,
		SubjectID:         result.SubjectID,
		CourseSemester:    fmt.Sprintf("%d", result.SemesterID), // Convert back to string
		CourseMaxSlot:     result.CourseMaxSlot,
		CourseCurrentSlot: result.CourseCurrentSlot,
	}, nil
}

func (cr *courseRepository) GetCourseById(ctx context.Context, courseId int32) (*entity.Course, error) {
	row, err := cr.readQueries.GetCourseById(ctx, courseId)
	if err != nil {
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	return &entity.Course{
		CourseID:          row.CourseID,
		SubjectID:         row.SubjectID,
		CourseSemester:    fmt.Sprintf("%d", row.SemesterID), // Convert to string
		CourseMaxSlot:     row.CourseMaxSlot,
		CourseCurrentSlot: row.CourseCurrentSlot,
	}, nil
}

func (cr *courseRepository) GetCourseBySubjectIdAndTerm(ctx context.Context, subjectId string, semester string) ([]*entity.Course, error) {
	// Convert semester string to int32
	semesterID, err := strconv.Atoi(semester)
	if err != nil {
		return nil, fmt.Errorf("invalid semester format: %w", err)
	}

	rows, err := cr.readQueries.GetCourseBySubjectIdAndTerm(ctx, sqlc.GetCourseBySubjectIdAndTermParams{
		Column1:   subjectId,
		SemesterID: int32(semesterID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get courses: %w", err)
	}

	var courses []*entity.Course
	for _, row := range rows {
		course := &entity.Course{
			CourseID:          row.CourseID,
			SubjectID:         row.SubjectID,
			CourseSemester:    fmt.Sprintf("%d", row.SemesterID), // Convert to string
			CourseMaxSlot:     row.CourseMaxSlot,
			CourseCurrentSlot: row.CourseCurrentSlot,
		}
		courses = append(courses, course)
	}

	return courses, nil
}

func (cr *courseRepository) DeleteCourse(ctx context.Context, courseId int32) error {
	_, err := cr.writeQueries.DeleteCourseById(ctx, courseId)
	if err != nil {
		return fmt.Errorf("failed to delete course: %w", err)
	}
	return nil
}

func NewCourseRepository(writeDB *sql.DB, readDB *sql.DB) repository.CourseRepository {
	return &courseRepository{
		writeDB:      writeDB,
		readDB:       readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}
