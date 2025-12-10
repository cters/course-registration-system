package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type registrationRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// GetRegistrationResults implements repository.RegistrationRepository.
func (rr *registrationRepository) GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error) {
	results, err := rr.readQueries.GetRegistrationByPeriodId(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration by semester ID: %w", err)
	}

	var registrations []*entity.Registration
	for _, result := range results {
		status := valueobject.RegistrationStatus(result.RegistrationStatus)
		registrations = append(registrations, &entity.Registration{
			RegistrationID:     result.RegistrationID,
			ClassID:            result.ClassID,
			StudentID:          result.StudentID,
			RegistrationStatus: status,
			RegistrationDate:   result.RegistrationDate,
		})
	}
	return registrations, nil
}

func (rr *registrationRepository) CreateRegistrationWithTx(ctx context.Context, studentID string, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error) {
	var err error

	tx, err := rr.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	qtx := rr.readQueries.WithTx(tx)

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

	status := valueobject.RegistrationStatus(result.RegistrationStatus)
	reg := &entity.Registration{
		RegistrationID:     result.RegistrationID,
		ClassID:            result.ClassID,
		StudentID:          result.StudentID,
		PeriodID:           result.PeriodID,
		GroupClass:         result.GroupClass,
		RegistrationStatus: status,
		RegistrationDate:   result.RegistrationDate,
	}

	return reg, nil
}

func (rr *registrationRepository) CheckUserRegisteredCourse(ctx context.Context, studentID string, classID int32) (bool, error) {
	params := sqlc.CheckUserRegisteredCourseParams{
		StudentID: studentID,
		ClassID:   classID,
	}
	count, err := rr.readQueries.CheckUserRegisteredCourse(ctx, params)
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
	err := rr.writeQueries.UpdateRegistrationStatus(ctx, params)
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
	result, err := rr.writeQueries.UpdateRegistrationStatusByClassIDAndStudentID(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to update registration status by class ID and student ID: %w", err)
	}
	return &entity.Registration{
		RegistrationID:     result.RegistrationID,
		StudentID:          result.StudentID,
		ClassID:            result.ClassID,
		RegistrationStatus: valueobject.RegistrationStatus(result.RegistrationStatus),
		RegistrationDate:   result.RegistrationDate,
	}, nil
}

func (rr *registrationRepository) GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error) {
	reg, err := rr.readQueries.GetRegistrationByID(ctx, registrationID)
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
		RegistrationStatus: valueobject.RegistrationStatus(reg.RegistrationStatus),
		RegistrationDate:   reg.RegistrationDate,
	}, nil
}

func (rr *registrationRepository) ListRegistrationsByStatus(
	ctx context.Context,
	status string,
	limit, offset int32,
) ([]*entity.Registration, error) {
	rows, err := rr.readQueries.ListRegistrationsByStatus(ctx, sqlc.ListRegistrationsByStatusParams{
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
			RegistrationStatus: valueobject.RegistrationStatus(r.RegistrationStatus),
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
	err := rr.writeQueries.ChangeCourse(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to change course: %w", err)
	}
	return nil
}

func (rr *registrationRepository) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error) {
	rows, err := rr.readQueries.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations by student ID: %w", err)
	}

	out := make([]*entity.Registration, 0, len(rows))
	for _, r := range rows {
		out = append(out, &entity.Registration{
			RegistrationID:     r.RegistrationID,
			StudentID:          r.StudentID,
			ClassID:            r.ClassID,
			RegistrationStatus: valueobject.RegistrationStatus(r.RegistrationStatus),
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) GetRegistrationsByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error) {
	rows, err := rr.readQueries.GetRegistrationsByStudentIdAndPeriodId(ctx, sqlc.GetRegistrationsByStudentIdAndPeriodIdParams{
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
			RegistrationStatus: valueobject.RegistrationStatus(r.RegistrationStatus),
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) GetSuccessfulRegistrationsClassIdsByStudentId(ctx context.Context, studentID string) ([]int32, error) {
	rows, err := rr.readQueries.GetSuccessfulRegistrationsClassIdsByStudentId(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get successful registrations class IDs by student ID: %w", err)
	}

	return rows, nil
}

func (rr *registrationRepository) GetSemesterById(ctx context.Context, semesterID int32) (*entity.Semester, error) {
	result, err := rr.readQueries.GetSemesterById(ctx, semesterID)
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

func NewRegistrationRepository(writeDB, readDB *sql.DB) repository.RegistrationRepository {
	return &registrationRepository{
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
		writeDB:      writeDB,
		readDB:       readDB,
	}
}
