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
	GetCourseBySubjectIdAndSemesterId(ctx context.Context, subjectId string, semesterID int32) ([]*entity.CourseWithSubject, error)
	DeleteCourse(ctx context.Context, courseId int32) error
	CheckCourseBySubjectIdAndSemesterId(ctx context.Context, subjectID string, semesterID int32) (bool, error)
}
