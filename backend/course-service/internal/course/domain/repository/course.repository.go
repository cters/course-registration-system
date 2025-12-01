package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type CourseRepository interface {
	GetFullCourseInfoById(ctx context.Context, courseId int32) (*entity.FullCourseInfo, error)
	CreateCourse(ctx context.Context, course *entity.Course) (*entity.Course, error)
	UpdateCourse(ctx context.Context, course *entity.Course) (*entity.Course, error)
	GetCourseById(ctx context.Context, courseId int32) (*entity.Course, error)
	GetCourseBySubjectIdAndTerm(ctx context.Context, subjectId string, term string) ([]*entity.Course, error)
	DeleteCourse(ctx context.Context, courseId int32) error
	CheckCourseBySubjectIdAndTerm(ctx context.Context, subjectID, CourseSemester string) (bool, error)
}