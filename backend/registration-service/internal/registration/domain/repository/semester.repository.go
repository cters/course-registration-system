package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type SemesterRepository interface {
	CreateSemester(ctx context.Context, semester *entity.Semester) (*entity.Semester, error)
	ListSemesters(ctx context.Context) ([]*entity.Semester, error)
	GetSemesterById(ctx context.Context, semesterID int32) (*entity.Semester, error)
}