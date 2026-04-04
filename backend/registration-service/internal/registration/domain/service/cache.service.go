package service

import (
	"context"
	"errors"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

var ErrSlotsFull = errors.New("no available slots")

// CacheService handles caching for frequently accessed data
type CacheService interface {
	GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.CacheableStudentEnrollmentFacts, error)

	GetSubjectRuleFact(ctx context.Context, subjectID string) (*entity.CacheableSubjectPrereqMask, error)

	BatchGetSubjectRuleFacts(ctx context.Context, subjectIDs []string) (map[string]*entity.CacheableSubjectPrereqMask, error)

	GetStudentPassedMask(ctx context.Context, studentID string) (*entity.CacheableStudentPassedMask, error)

	GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.CacheableStudentEnrollmentFacts, error)

	GetSubjectRuleFact(ctx context.Context, subjectID string) (*entity.CacheableSubjectPrereqMask, error)

	GetStudentPassedMask(ctx context.Context, studentID string) (*entity.CacheableStudentPassedMask, error)

	GetClassFact(ctx context.Context, classID int32) (*course.GetClassFactResponse, error)

	InvalidateClassFact(ctx context.Context, classID int32) error

	GetPeriodInfo(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error)

	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error)

	InvalidatePeriodInfo(ctx context.Context, periodID int32) error

	GetRegistrationPeriodsFiltered(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error)

	GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*dto.RegistrationPeriodsRes, error)

	// Pattern: reg_periods:sem_{semesterID}:*
	InvalidateRegistrationPeriodsBySemester(ctx context.Context, semesterID int32) error

	InvalidateRegistrationPeriods(ctx context.Context) error

	GetSemesterInfo(ctx context.Context, semesterID int32) (*entity.Semester, error)

	InvalidateSemesterInfo(ctx context.Context, semesterID int32) error

	GetStudentRegistrations(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error)

	// WriteStudentRegistrations overwrites the student's registration cache directly (write-through).
	// Use instead of invalidating after enroll/withdraw to keep the cache populated.
	WriteStudentRegistrations(ctx context.Context, studentID string, periodID int32, regs []*entity.Registration) error

	InvalidateStudentRegistrations(ctx context.Context, studentID string, periodID int32) error

	ReserveSlot(ctx context.Context, classID int32, capacity int32) error

	ReleaseSlot(ctx context.Context, classID int32) error

	// IsEnrolled checks if a class_id already exists in the student's enrolled set.
	// Returns (true, nil) if enrolled, (false, nil) if not, (false, err) on Redis failure.
	IsEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) (bool, error)

	// AddEnrolled adds a class_id to the student's enrolled set after successful enrollment.
	AddEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) error

	// RemoveEnrolled removes a class_id from the student's enrolled set (after withdraw/change).
	RemoveEnrolled(ctx context.Context, studentID string, periodID int32, classID int32) error

	// WarmEnrolledSet loads all enrolled class_ids from DB into the Redis Set.
	// Called during cache warming (e.g. when registration period opens or student logs in).
	WarmEnrolledSet(ctx context.Context, studentID string, periodID int32) error
}
