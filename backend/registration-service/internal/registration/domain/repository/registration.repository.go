package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationRepository interface {
	CreateRegistrationWithTx(ctx context.Context, studentID, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error)
	CheckUserRegisteredCourse(ctx context.Context, studentID, courseID int32) (bool, error)
	UpdateRegistrationStatus(ctx context.Context, registrationID int32, status string) error
	UpdateRegistrationStatusByCourseIDAndStudentID(ctx context.Context, courseID int32, studentID int32, status string) error
	GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error)
	ListRegistrationsByStatus(
		ctx context.Context,
		status string,
		limit, offset int32,
	) ([]*entity.Registration, error)

	ChangeCourse(ctx context.Context, courseID int32, studentID int32, newCourseID int32) error

	GetRegistrationsByStudentId(ctx context.Context, studentID int32) ([]*entity.Registration, error)
	GetRegistrationPeriods(ctx context.Context, periodID int32) ([]*entity.RegistrationPeriods, error)
	GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error)
	CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error)
	CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error)
	CreateSemester(ctx context.Context, semester *entity.Semester) (*entity.Semester, error)
}
