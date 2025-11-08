package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type RegistrationRepository interface {
	CreateRegistrationWithTx(ctx context.Context, studentID string, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error)
	CheckUserRegisteredCourse(ctx context.Context, studentID string, classId int32) (bool, error)
	UpdateRegistrationStatus(ctx context.Context, registrationID int32, status string) error
	UpdateRegistrationStatusByClassIDAndStudentID(ctx context.Context, classID int32, studentID string, status string) (*entity.Registration, error)
	GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error)
	ListRegistrationsByStatus(
		ctx context.Context,
		status string,
		limit, offset int32,
	) ([]*entity.Registration, error)

	ChangeCourse(ctx context.Context, courseID int32, studentID string, newCourseID int32) error

	GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error)
	GetRegistrationPeriods(ctx context.Context) ([]*entity.RegistrationPeriods, error)
	GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error)
	CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error)
	CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error)
	CreateSemester(ctx context.Context, semester *entity.Semester) (*entity.Semester, error)
	DeleteRegistrationLogsByRegistrationID(ctx context.Context, registrationID int32) error

	// Update active state of a registration period
	SetRegistrationPeriodActive(ctx context.Context, periodID int32, isActive bool) error

	// Get registration period by ID
	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error)

	// Get registrations by student ID and period ID
	GetRegistrationsByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error)

	// Get Semester By ID
	GetSemesterById(ctx context.Context, semesterID int32) (*entity.Semester, error)
}
