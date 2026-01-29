package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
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

// func (rr *registrationRepository) CreateRegistrationWithTx(ctx context.Context, studentID string, classID, periodID, courseID int32, groupClass string) (*entity.Registration, error) {
// 	var err error

// 	tx, err := rr.writeDB.BeginTx(ctx, nil)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to begin transaction: %w", err)
// 	}

// 	qtx := rr.readQueries.WithTx(tx)

// 	defer func() {
// 		if p := recover(); p != nil {
// 			_ = tx.Rollback()
// 			panic(p)
// 		} else if err != nil {
// 			_ = tx.Rollback()
// 		} else {
// 			err = tx.Commit()
// 			if err != nil {
// 				err = fmt.Errorf("failed to commit transaction: %w", err)
// 			}
// 		}
// 	}()

// 	var result sqlc.CreateRegistrationRow
// 	params := sqlc.CreateRegistrationParams{
// 		StudentID:  studentID,
// 		ClassID:    classID,
// 		PeriodID:   periodID,
// 		CourseID:   courseID,
// 		GroupClass: groupClass,
// 	}
// 	result, err = qtx.CreateRegistration(ctx, params)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create registration: %w", err)
// 	}

// 	status := valueobject.RegistrationStatus(result.RegistrationStatus)
// 	reg := &entity.Registration{
// 		RegistrationID:     result.RegistrationID,
// 		ClassID:            result.ClassID,
// 		StudentID:          result.StudentID,
// 		PeriodID:           result.PeriodID,
// 		GroupClass:         result.GroupClass,
// 		RegistrationStatus: status,
// 		RegistrationDate:   result.RegistrationDate,
// 	}

// 	return reg, nil
// }

func (rr *registrationRepository) CheckUserRegisteredClass(ctx context.Context, studentID string, classID int32) (bool, error) {
	params := sqlc.CheckUserRegisteredClassParams{
		StudentID: studentID,
		ClassID:   classID,
	}
	result, err := rr.readQueries.CheckUserRegisteredClass(ctx, params)
	if err != nil {
		return false, fmt.Errorf("failed to check user registered course: %w", err)
	}
	return result, nil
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

func (rr *registrationRepository) ChangeClass(ctx context.Context, classID int32, studentID string, newClassID int32) error {
	params := sqlc.ChangeClassParams{
		ClassID:   classID,
		StudentID: studentID,
		ClassID_2: newClassID,
	}
	err := rr.writeQueries.ChangeClass(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to change class: %w", err)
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

// CreateRegistrationWithTxRefactored creates registration with denormalized fields
// Parameters: subject_credits (snapshot), subject_id (denormalized), version (optimistic lock)
func (rr *registrationRepository) CreateRegistrationWithTx(ctx context.Context, registration *entity.Registration) (int32, error) {
	var err error

	tx, err := rr.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}

	qtx := rr.readQueries.WithTx(tx)

	var registrationID int32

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

	// Call new CreateRegistrationRefactored query with denormalized fields
	result, err := qtx.CreateRegistration(ctx, sqlc.CreateRegistrationParams{
		StudentID:      registration.StudentID,
		ClassID:        registration.ClassID,
		PeriodID:       registration.PeriodID,
		CourseID:       registration.CourseID,
		GroupClass:     registration.GroupClass,
		SubjectCredits: int16(registration.SubjectCredits),
		SubjectID:      registration.SubjectID,
	})

	if err != nil {
		return 0, fmt.Errorf("failed to create registration: %w", err)
	}

	registrationID = result.RegistrationID
	return registrationID, nil
}

// GetRegistrationByClassIdAndStudentId fetches registration by class and student
func (rr *registrationRepository) GetRegistrationByClassIdAndStudentId(ctx context.Context, classID int32, studentID string) (*entity.Registration, error) {
	row, err := rr.readQueries.GetRegistrationByClassIdAndStudentId(ctx, sqlc.GetRegistrationByClassIdAndStudentIdParams{
		ClassID:   classID,
		StudentID: studentID,
	})

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get registration: %w", err)
	}

	return &entity.Registration{
		RegistrationID:     row.RegistrationID,
		StudentID:          row.StudentID,
		ClassID:            row.ClassID,
		PeriodID:           row.PeriodID,
		CourseID:           row.CourseID,
		GroupClass:         row.GroupClass,
		SubjectCredits:     int32(row.SubjectCredits),
		SubjectID:          row.SubjectID,
		SemesterID: 	   row.SemesterID,
		Version:            row.Version,
		RegistrationStatus: valueobject.RegistrationStatus(row.RegistrationStatus),
		RegistrationDate:   row.RegistrationDate,
	}, nil
}

// UpdateRegistrationChangeClass updates registration with optimistic locking
// Used in: ChangeClassRefactored
func (rr *registrationRepository) UpdateRegistrationChangeClass(ctx context.Context, request *repository.RegistrationChangeClassRequest) error {
	result, err := rr.writeQueries.UpdateRegistrationChangeClass(ctx, sqlc.UpdateRegistrationChangeClassParams{
		RegistrationID:    request.RegistrationID,
		ClassID:           request.NewClassID,
		Version:           request.OldVersion,
	})

	if err != nil {
		return fmt.Errorf("failed to update registration: %w", err)
	}

	// Check if update succeeded (optimistic lock)
	if result == 0 {
		return sql.ErrNoRows // Version mismatch
	}

	return nil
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

// GetSuccessfulRegistrationsByStudentAndSemester fetches all successful registrations for a student in a semester
// Used to calculate DISTINCT subject credits (each subject only counts once per semester)
func (rr *registrationRepository) GetSuccessfulRegistrationsByStudentAndSemester(
	ctx context.Context,
	studentID string,
	semesterID int32,
) ([]*entity.Registration, error) {
	// TODO: Create SQLC query: GetSuccessfulRegistrationsByStudentAndSemester
	// Query should:
	// SELECT * FROM go_registration
	// WHERE student_id = $1 
	//   AND semester_id = $2 
	//   AND registration_status = 'success'
	// Expected fields: RegistrationID, StudentID, ClassID, SubjectID, SubjectCredits, RegistrationStatus
	
	// For now, return empty slice (will be replaced with actual sqlc query)
	return make([]*entity.Registration, 0), nil
}

// RecalculateStudentSemesterCredit recalculates and persists DISTINCT subject credits
// Executes RecalculateDistinctCreditsForSemester query which:
// 1. Finds all DISTINCT subjects registered successfully in the semester
// 2. Sums their credits
// 3. UPSERTs the go_student_semester_credit record
func (rr *registrationRepository) RecalculateStudentSemesterCredit(
	ctx context.Context,
	studentID string,
	semesterID int32,
) error {
	return rr.writeQueries.RecalculateDistinctCreditsForSemester(
		ctx,
		sqlc.RecalculateDistinctCreditsForSemesterParams{
			StudentID:  studentID,
			SemesterID: semesterID,
		},
	)
}

func (rr *registrationRepository) GetStudentSemesterTotalCredits(ctx context.Context, studentID string, semesterID int32) (int32, error) {
	totalCredits, err := rr.readQueries.GetStudentSemesterCredit(ctx, sqlc.GetStudentSemesterCreditParams{
		StudentID:  studentID,
		SemesterID: semesterID,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // No credits yet
		}
		return 0, fmt.Errorf("failed to get student semester total credits: %w", err)
	}
	return int32(totalCredits), nil
}

func (rr *registrationRepository) AtomicIncrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32, studentMaxCredits int32) (int64, error) {
	result, err := rr.writeQueries.AtomicIncrementStudentCredits(ctx, sqlc.AtomicIncrementStudentCreditsParams{
		StudentID:        studentID,
		SemesterID:       semesterID,
		TotalCredits:     classCredits,
		MaxCredits:       studentMaxCredits,
	})
	if err != nil {
        return 0, err
    }

	return result, nil
}

func (rr *registrationRepository) AtomicDecrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32) (int64, error) {
	result, err := rr.writeQueries.AtomicDecrementStudentCredits(ctx, sqlc.AtomicDecrementStudentCreditsParams{
		StudentID:    studentID,
		SemesterID:   semesterID,
		TotalCredits: classCredits,
	})
	if err != nil {
		return 0, err
	}
	return result, nil
}

// ═════════════════════════════════════════════════════════════════════════════
// Registration Count Methods (Atomic Operations)
// ═════════════════════════════════════════════════════════════════════════════

func (rr *registrationRepository) AtomicIncrementRegistrationCount(ctx context.Context, classID int32, theoryCapacity int32) (int64, error) {
	result, err := rr.writeQueries.AtomicIncrementRegistrationCount(ctx, sqlc.AtomicIncrementRegistrationCountParams{
		ClassID:           classID,
		RegistrationCount: theoryCapacity,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to increment registration count for class %d: %w", classID, err)
	}
	return result, nil
}

// AtomicDecrementRegistrationCount atomically decrements the registration count for a class
func (rr *registrationRepository) AtomicDecrementRegistrationCount(ctx context.Context, classID int32) (int64, error) {
	result, err := rr.writeQueries.AtomicDecrementRegistrationCount(ctx, classID)
	if err != nil {
		return 0, fmt.Errorf("failed to decrement registration count for class %d: %w", classID, err)
	}
	return result, nil
}

// GetRegistrationCount fetches the current registration count for a class
// Returns the count value (0 if not found)
func (rr *registrationRepository) GetRegistrationCount(ctx context.Context, classID int32) (int32, error) {
	row, err := rr.readQueries.GetRegistrationCount(ctx, classID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // Class has no registration count yet
		}
		return 0, fmt.Errorf("failed to get registration count for class %d: %w", classID, err)
	}
	return int32(row.RegistrationCount), nil
}

func (rr *registrationRepository) GetRegistrationCounts(ctx context.Context, classIDs []int32) (map[int32]int32, error) {
	rows, err := rr.readQueries.GetRegistrationCounts(ctx, classIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration counts: %w", err)
	}

	result := make(map[int32]int32)
	for _, row := range rows {
		result[row.ClassID] = int32(row.RegistrationCount)
	}
	return result, nil
}

// UpsertRegistrationCount creates or updates the registration count record for a class
// Used to initialize registration_count table when a class is created
// Returns the class_id on success
func (rr *registrationRepository) UpsertRegistrationCount(ctx context.Context, classID int32) (int32, error) {
	result, err := rr.writeQueries.UpsertRegistrationCount(ctx, classID)
	if err != nil {
		return 0, fmt.Errorf("failed to upsert registration count for class %d: %w", classID, err)
	}
	return result, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// ExecuteEnrollmentTx: Single ACID Transaction
// ═══════════════════════════════════════════════════════════════════════════════
//
// This method executes all enrollment operations in a single database transaction:
//   1. Increment student credits (no limit check)
//   2. Reserve class slot (atomic increment with capacity check)
//   3. Create registration record
//
// Error handling:
//   - ErrClassFull: Class has reached capacity
//   - Other errors: Database/infrastructure failures
func (rr *registrationRepository) ExecuteEnrollmentTx(
	ctx context.Context,
	input *repository.EnrollmentTxInput,
) (*repository.EnrollmentTxResult, error) {
	tx, err := rr.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	// Ensure rollback on panic or error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	qtx := rr.writeQueries.WithTx(tx)

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 1: Increment student credits (no limit check in DB)
	// ─────────────────────────────────────────────────────────────────────────
	err = qtx.IncrementStudentCredits(ctx, sqlc.IncrementStudentCreditsParams{
		StudentID:    input.StudentID,
		SemesterID:   input.SemesterID,
		TotalCredits: input.SubjectCredits,
		MaxCredits:   input.MaxCredits,
	})
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("increment student credits: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 2: Reserve class slot (atomic increment with capacity check)
	// ─────────────────────────────────────────────────────────────────────────
	slotAffected, err := qtx.AtomicIncrementRegistrationCount(ctx, sqlc.AtomicIncrementRegistrationCountParams{
		ClassID:           input.ClassID,
		RegistrationCount: input.TheoryCapacity,
	})
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("increment registration count: %w", err)
	}
	if slotAffected == 0 {
		_ = tx.Rollback()
		return nil, fmt.Errorf("class is full: %w", domainerrors.ErrClassFull)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 3: Create registration record
	// ─────────────────────────────────────────────────────────────────────────
	result, err := qtx.CreateRegistration(ctx, sqlc.CreateRegistrationParams{
		StudentID:      input.StudentID,
		ClassID:        input.ClassID,
		PeriodID:       input.PeriodID,
		CourseID:       input.CourseID,
		GroupClass:     input.GroupClass,
		SubjectCredits: int16(input.SubjectCredits),
		SubjectID:      input.SubjectID,
	})
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("create registration: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// COMMIT: All operations succeeded
	// ─────────────────────────────────────────────────────────────────────────
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return &repository.EnrollmentTxResult{
		RegistrationID: result.RegistrationID,
	}, nil
}

func (rr *registrationRepository) ExecuteWithdrawTx(ctx context.Context, input *repository.WithdrawTxInput) error {
	tx, err := rr.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	
	// Ensure rollback on panic or error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	qtx := rr.writeQueries.WithTx(tx)
	
	// ─────────────────────────────────────────────────────────────────────────
	// STEP 1: Release student credits (decrement)
	// ─────────────────────────────────────────────────────────────────────────
	err = qtx.DecrementStudentCredits(ctx, sqlc.DecrementStudentCreditsParams{
		StudentID:    input.StudentID,
		SemesterID:   input.SemesterID,
		TotalCredits: input.SubjectCredits,
	})
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("decrement student credits: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 2: Release class slot (decrement)
	// ─────────────────────────────────────────────────────────────────────────
	_, err = qtx.AtomicDecrementRegistrationCount(ctx, input.ClassID)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("decrement registration count: %w", err)
	}
	
	// ─────────────────────────────────────────────────────────────────────────
	// STEP 3: Update registration status to 'withdrawn'
	// ─────────────────────────────────────────────────────────────────────────
	err = qtx.UpdateRegistrationStatus(ctx, sqlc.UpdateRegistrationStatusParams{
		RegistrationID:     input.RegistrationID,
		RegistrationStatus: "withdrawn",
	})
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("update registration status: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// COMMIT: All operations succeeded
	// ─────────────────────────────────────────────────────────────────────────
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	
	return nil
}

func (rr *registrationRepository) ExecuteChangeClassTx(ctx context.Context, input *repository.ChangeClassTxInput) error {
	tx, err := rr.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	
	// Ensure rollback on panic or error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	qtx := rr.writeQueries.WithTx(tx)
	
	// ─────────────────────────────────────────────────────────────────────────
	// STEP 1: Reserve new class slot (atomic increment with capacity check)
	// ─────────────────────────────────────────────────────────────────────────
	slotAffected, err := qtx.AtomicIncrementRegistrationCount(ctx, sqlc.AtomicIncrementRegistrationCountParams{
		ClassID:           input.NewClassID,
		RegistrationCount: input.TheoryCapacity,
	})
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("increment registration count for new class: %w", err)
	}
	if slotAffected == 0 {
		_ = tx.Rollback()
		return fmt.Errorf("new class is full: %w", domainerrors.ErrClassFull)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 2: Update registration to new class
	// ─────────────────────────────────────────────────────────────────────────
	_, err = qtx.UpdateRegistrationChangeClass(ctx, sqlc.UpdateRegistrationChangeClassParams{
		RegistrationID:    input.RegistrationID,
		ClassID:           input.NewClassID,
		Version:           input.OldVersion,
	})
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("update registration to new class: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// STEP 3: Release old class slot (decrement)
	// ─────────────────────────────────────────────────────────────────────────	
	_, err = qtx.AtomicDecrementRegistrationCount(ctx, input.OldClassID)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("decrement registration count for old class: %w", err)
	}

	// ─────────────────────────────────────────────────────────────────────────
	// COMMIT: All operations succeeded
	// ─────────────────────────────────────────────────────────────────────────
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	
	return nil
}

func NewRegistrationRepository(writeDB, readDB *sql.DB) repository.RegistrationRepository {
	return &registrationRepository{
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
		writeDB:      writeDB,
		readDB:       readDB,
	}
}


