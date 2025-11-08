package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type registrationRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// CreateSemester implements repository.RegistrationRepository.
func (rr *registrationRepository) CreateSemester(ctx context.Context, semester *entity.Semester) (*entity.Semester, error) {
	params := sqlc.CreateSemesterParams{
		SemesterCode: semester.SemesterCode,
		SemesterName: semester.SemesterName,
		StartDate:    semester.StartDate,
		EndDate:      semester.EndDate,
		IsActive:     semester.IsActive,
	}

	result, err := rr.queries.CreateSemester(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create semester: %w", err)
	}
	return &entity.Semester{
		SemesterID:   result.SemesterID,
		SemesterCode: result.SemesterCode,
		SemesterName: result.SemesterName,
		StartDate:    result.StartDate,
		EndDate:      result.EndDate,
		IsActive:     result.IsActive,
	}, nil
}

// CreateRegistrationLog implements repository.RegistrationRepository.
func (rr *registrationRepository) CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error) {
	params := sqlc.CreateRegistrationLogParams{
		RegistrationID: log.RegistrationID,
		Action:         log.Action,
	}

	result, err := rr.queries.CreateRegistrationLog(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration log: %w", err)
	}

	return &entity.RegistrationLog{
		LogID:          result.LogID,
		RegistrationID: result.RegistrationID,
		Action:         result.Action,
	}, nil
}

// CreateRegistrationPeriod implements repository.RegistrationRepository.
func (rr *registrationRepository) CreateRegistrationPeriod(ctx context.Context, period *entity.RegistrationPeriods) (*entity.RegistrationPeriods, error) {
	params := sqlc.CreateRegistrationPeriodParams{
		SemesterID:        period.SemesterID,
		PeriodName:        period.PeriodName,
		PeriodDescription: period.PeriodDescription,
		StartDate:         period.StartDate,
		EndDate:           period.EndDate,
		IsActive:          period.IsActive,
	}

	result, err := rr.queries.CreateRegistrationPeriod(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration period: %w", err)
	}

	return &entity.RegistrationPeriods{
		PeriodID:          result.PeriodID,
		SemesterID:        result.SemesterID,
		PeriodName:        result.PeriodName,
		PeriodDescription: result.PeriodDescription,
		StartDate:         result.StartDate,
		EndDate:           result.EndDate,
		IsActive:          result.IsActive,
	}, nil
}

// GetRegistrationResults implements repository.RegistrationRepository.
func (rr *registrationRepository) GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error) {
	results, err := rr.queries.GetRegistrationByPeriodId(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration by semester ID: %w", err)
	}

	var registrations []*entity.Registration
	for _, result := range results {
		registrations = append(registrations, &entity.Registration{
			RegistrationID:     result.RegistrationID,
			ClassID:            result.ClassID,
			StudentID:          result.StudentID,
			RegistrationStatus: result.RegistrationStatus,
			RegistrationDate:   result.RegistrationDate,
		})
	}
	return registrations, nil
}

// GetRegistrationPeriods implements repository.RegistrationRepository.
func (rr *registrationRepository) GetRegistrationPeriods(ctx context.Context) ([]*entity.RegistrationPeriods, error) {
	results, err := rr.queries.GetRegistrationPeriods(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration by ID: %w", err)
	}
	var registrationPeriods []*entity.RegistrationPeriods
	for _, result := range results {
		registrationPeriods = append(registrationPeriods, &entity.RegistrationPeriods{
			PeriodID:          result.PeriodID,
			SemesterID:        result.SemesterID,
			SemesterCode:      result.SemesterCode,
			SemesterName:      result.SemesterName,
			PeriodName:        result.PeriodName,
			PeriodDescription: result.PeriodDescription,
			StartDate:         result.StartDate,
			EndDate:           result.EndDate,
			IsActive:          result.IsActive,
		})
	}
	return registrationPeriods, nil
}

// SetRegistrationPeriodActive implements repository.RegistrationRepository.
func (rr *registrationRepository) SetRegistrationPeriodActive(ctx context.Context, periodID int32, isActive bool) error {
	_, err := rr.db.ExecContext(ctx,
		"UPDATE go_registration_periods SET is_active = $1, updated_at = CURRENT_TIMESTAMP WHERE period_id = $2",
		isActive, periodID,
	)
	if err != nil {
		return fmt.Errorf("failed to update registration period active state: %w", err)
	}
	return nil
}

// GetRegistrationPeriodById implements repository.RegistrationRepository.
func (rr *registrationRepository) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error) {
	result, err := rr.queries.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("registration period not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get registration period by ID: %w", err)
	}

	return &entity.RegistrationPeriods{
		PeriodID:          result.PeriodID,
		SemesterID:        result.SemesterID,
		PeriodName:        result.PeriodName,
		PeriodDescription: result.PeriodDescription,
		StartDate:         result.StartDate,
		EndDate:           result.EndDate,
		IsActive:          result.IsActive,
	}, nil
}

func (rr *registrationRepository) DeleteRegistrationLogsByRegistrationID(ctx context.Context, registrationID int32) error {
	err := rr.queries.DeleteRegistrationLogsByRegistrationID(ctx, registrationID)
	if err != nil {
		return fmt.Errorf("failed to delete registration logs by registration ID: %w", err)
	}
	return nil
}

func (rr *registrationRepository) CreateRegistrationWithTx(ctx context.Context, studentID string, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error) {
	var err error

	tx, err := rr.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	qtx := rr.queries.WithTx(tx)

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
			if err != nil {
				err = fmt.Errorf("failed to commit transaction: %w", err)
			}
		}
	}()

	var result sqlc.CreateRegistrationRow
	params := sqlc.CreateRegistrationParams{
		StudentID:  studentID,
		ClassID:    classID,
		PeriodID:   periodID,
		CourseID:   courseID,
		GroupClass: groupClass,
	}
	result, err = qtx.CreateRegistration(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration: %w", err)
	}

	reg := &entity.Registration{
		RegistrationID:     result.RegistrationID,
		ClassID:            result.ClassID,
		StudentID:          result.StudentID,
		PeriodID:           result.PeriodID,
		GroupClass:         result.GroupClass,
		RegistrationStatus: result.RegistrationStatus,
		RegistrationDate:   result.RegistrationDate,
	}

	return reg, nil
}

func (rr *registrationRepository) CheckUserRegisteredCourse(ctx context.Context, studentID string, classID int32) (bool, error) {
	params := sqlc.CheckUserRegisteredCourseParams{
		StudentID: studentID,
		ClassID:   classID,
	}
	count, err := rr.queries.CheckUserRegisteredCourse(ctx, params)
	if err != nil {
		return false, fmt.Errorf("failed to check user registered course: %w", err)
	}
	return count > 0, nil
}

func (rr *registrationRepository) UpdateRegistrationStatus(ctx context.Context, registrationID int32, status string) error {
	params := sqlc.UpdateRegistrationStatusParams{
		RegistrationID:     registrationID,
		RegistrationStatus: status,
	}
	err := rr.queries.UpdateRegistrationStatus(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update registration status: %w", err)
	}
	return nil
}

func (rr *registrationRepository) UpdateRegistrationStatusByClassIDAndStudentID(ctx context.Context, classID int32, studentID, status string) (*entity.Registration, error) {
	params := sqlc.UpdateRegistrationStatusByClassIDAndStudentIDParams{
		ClassID:            classID,
		StudentID:          studentID,
		RegistrationStatus: status,
	}
	result, err := rr.queries.UpdateRegistrationStatusByClassIDAndStudentID(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to update registration status by class ID and student ID: %w", err)
	}
	return &entity.Registration{
		RegistrationID:     result.RegistrationID,
		StudentID:          result.StudentID,
		ClassID:            result.ClassID,
		RegistrationStatus: result.RegistrationStatus,
		RegistrationDate:   result.RegistrationDate,
	}, nil
}

func (rr *registrationRepository) GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error) {
	reg, err := rr.queries.GetRegistrationByID(ctx, registrationID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("registration not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get registration by ID: %w", err)
	}

	return &entity.Registration{
		RegistrationID:     reg.RegistrationID,
		StudentID:          reg.StudentID,
		ClassID:            reg.ClassID,
		RegistrationStatus: reg.RegistrationStatus,
		RegistrationDate:   reg.RegistrationDate,
	}, nil
}

func (rr *registrationRepository) ListRegistrationsByStatus(
	ctx context.Context,
	status string,
	limit, offset int32,
) ([]*entity.Registration, error) {
	rows, err := rr.queries.ListRegistrationsByStatus(ctx, sqlc.ListRegistrationsByStatusParams{
		RegistrationStatus: status,
		Limit:              limit,
		Offset:             offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list registrations by status: %w", err)
	}
	out := make([]*entity.Registration, 0, len(rows))
	for _, r := range rows {
		out = append(out, &entity.Registration{
			RegistrationID:     r.RegistrationID,
			StudentID:          r.StudentID,
			ClassID:            r.ClassID,
			RegistrationStatus: r.RegistrationStatus,
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) ChangeCourse(ctx context.Context, classID int32, studentID string, newClassID int32) error {
	params := sqlc.ChangeCourseParams{
		ClassID:   classID,
		StudentID: studentID,
		ClassID_2: newClassID,
	}
	err := rr.queries.ChangeCourse(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to change course: %w", err)
	}
	return nil
}

func (rr *registrationRepository) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error) {
	rows, err := rr.queries.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations by student ID: %w", err)
	}

	out := make([]*entity.Registration, 0, len(rows))
	for _, r := range rows {
		out = append(out, &entity.Registration{
			RegistrationID:     r.RegistrationID,
			StudentID:          r.StudentID,
			ClassID:            r.ClassID,
			RegistrationStatus: r.RegistrationStatus,
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) GetRegistrationsByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error) {
	rows, err := rr.queries.GetRegistrationsByStudentIdAndPeriodId(ctx, sqlc.GetRegistrationsByStudentIdAndPeriodIdParams{
		StudentID: studentID,
		PeriodID:  periodID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations by student ID and period ID: %w", err)
	}

	out := make([]*entity.Registration, 0, len(rows))
	for _, r := range rows {
		out = append(out, &entity.Registration{
			RegistrationID:     r.RegistrationID,
			StudentID:          r.StudentID,
			ClassID:            r.ClassID,
			PeriodID:           r.PeriodID,
			CourseID:           r.CourseID,
			GroupClass:         r.GroupClass,
			RegistrationStatus: r.RegistrationStatus,
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) GetSemesterById(ctx context.Context, semesterID int32) (*entity.Semester, error) {
	result, err := rr.queries.GetSemesterById(ctx, semesterID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("semester not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get semester by ID: %w", err)
	}

	return &entity.Semester{
		SemesterID:   result.SemesterID,
		SemesterCode: result.SemesterCode,
		SemesterName: result.SemesterName,
		StartDate:    result.StartDate,
		EndDate:      result.EndDate,
		IsActive:     result.IsActive,
	}, nil
}

func NewRegistrationRepository(db *sql.DB) repository.RegistrationRepository {
	return &registrationRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}
