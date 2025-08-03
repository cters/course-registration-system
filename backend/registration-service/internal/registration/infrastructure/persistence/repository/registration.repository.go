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

func (rr *registrationRepository) CreateRegistrationWithTx(ctx context.Context, studentID, courseID int32, courseTerm string) (*entity.Registration, error) {
	var result sqlc.GoRegistration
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

	params := sqlc.CreateRegistrationParams{
		StudentID:  studentID,
		CourseID:   courseID,
		CourseTerm: courseTerm,
	}

	result, err = qtx.CreateRegistration(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration: %w", err)
	}

	reg := &entity.Registration{
		RegistrationID:     result.RegistrationID,
		CourseID:           result.CourseID,
		StudentID:          result.StudentID,
		CourseTerm:         result.CourseTerm,
		RegistrationStatus: result.RegistrationStatus,
		RegistrationDate:   result.RegistrationDate,
	}

	return reg, nil
}

func (rr *registrationRepository) CheckUserRegisteredCourse(ctx context.Context, studentID, courseID int32) (bool, error) {
	params := sqlc.CheckUserRegisteredCourseParams{
		StudentID: studentID,
		CourseID:  courseID,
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

func (rr *registrationRepository) UpdateRegistrationStatusByCourseIDAndStudentID(ctx context.Context, courseID int32, studentID int32, status string) error {
	params := sqlc.UpdateRegistrationStatusByCourseIDAndStudentIDParams{
		CourseID:           courseID,
		StudentID:          studentID,
		RegistrationStatus: status,
	}
	err := rr.queries.UpdateRegistrationStatusByCourseIDAndStudentID(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update registration status by course ID and student ID: %w", err)
	}
	return nil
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
		CourseID:           reg.CourseID,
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
			CourseID:           r.CourseID,
			RegistrationStatus: r.RegistrationStatus,
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func (rr *registrationRepository) ChangeCourse(ctx context.Context, courseID int32, studentID int32, newCourseID int32) error {
	params := sqlc.ChangeCourseParams{
		CourseID:   courseID,
		StudentID:  studentID,
		CourseID_2: newCourseID,
	}
	err := rr.queries.ChangeCourse(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to change course: %w", err)
	}
	return nil
}

func (rr *registrationRepository) GetRegistrationsByStudentId(ctx context.Context, studentID int32) ([]*entity.Registration, error) {
	rows, err := rr.queries.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations by student ID: %w", err)
	}

	out := make([]*entity.Registration, 0, len(rows))
	for _, r := range rows {
		out = append(out, &entity.Registration{
			RegistrationID:     r.RegistrationID,
			StudentID:          r.StudentID,
			CourseID:           r.CourseID,
			RegistrationStatus: r.RegistrationStatus,
			RegistrationDate:   r.RegistrationDate,
		})
	}
	return out, nil
}

func NewRegistrationRepository(db *sql.DB) repository.RegistrationRepository {
	return &registrationRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}
