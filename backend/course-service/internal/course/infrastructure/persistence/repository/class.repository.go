package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
)

type classRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// GetClassById implements repository.ClassRepository.
func (cr *classRepository) GetClassById(ctx context.Context, classID int32) (*entity.Class, error) {
	out, err := cr.readQueries.GetClassByID(ctx, classID)
	if err != nil {
		return nil, fmt.Errorf("failed to get class by id: %w", err)
	}

	return &entity.Class{
		ClassID:              out.ClassID,
		SemesterID:           out.SemesterID,
		CourseID:             out.CourseID,
		ClassSemester:        out.ClassSemester,
		GroupClass:           out.GroupClass,
		RoomID:               utils.NullInt32WithDefault(out.RoomID, 0),
		Language:             utils.NullStringWithDefault(out.Language, "Vietnamese"),
		ClassEnrollment:      out.ClassEnrollment,
		TheoryLecturer:       utils.NullStringWithDefault(out.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(out.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(out.PracticeRoomID, 0),
		TheoryCapacity:       out.TheoryCapacity,
		PracticeCapacity:     out.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(out.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(out.PracticeInstructorID, ""),
		Version:              out.Version,
		CreatedAt:            utils.NullTimeWithDefault(out.CreatedAt, time.Now()),
		UpdatedAt:            utils.NullTimeWithDefault(out.UpdatedAt, time.Now()),
	}, nil
}

// CreateClass implements repository.ClassRepository.
func (cr *classRepository) CreateClass(ctx context.Context, class *entity.Class) (*entity.Class, error) {
	if class == nil {
		return nil, fmt.Errorf("class cannot be nil")
	}

	out, err := cr.writeQueries.CreateClass(ctx, sqlc.CreateClassParams{
		SemesterID:           class.SemesterID,
		CourseID:             class.CourseID,
		SubjectID:            class.SubjectID,
		ClassSemester:        class.ClassSemester,
		GroupClass:           class.GroupClass,
		RoomID:               utils.ToNullInt32(&class.RoomID),
		Language:             utils.ToNullString(&class.Language),
		TheoryLecturer:       utils.ToNullString(&class.TheoryLecturer),
		PracticeLecturer:     utils.ToNullString(&class.PracticeLecturer),
		PracticeRoomID:       utils.ToNullInt32(&class.PracticeRoomID),
		TheoryCapacity:       class.TheoryCapacity,
		PracticeCapacity:     class.PracticeCapacity,
		TheoryInstructorID:   utils.ToNullString(&class.TheoryInstructorID),
		PracticeInstructorID: utils.ToNullString(&class.PracticeInstructorID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create course: %w", err)
	}

	return &entity.Class{
		ClassID:              out.ClassID,
		SemesterID:           out.SemesterID,
		CourseID:             out.CourseID,
		ClassSemester:        out.ClassSemester,
		GroupClass:           out.GroupClass,
		RoomID:               utils.NullInt32WithDefault(out.RoomID, 0),
		Language:             utils.NullStringWithDefault(out.Language, "Vietnamese"),
		ClassEnrollment:      out.ClassEnrollment,
		TheoryLecturer:       utils.NullStringWithDefault(out.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(out.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(out.PracticeRoomID, 0),
		TheoryCapacity:       out.TheoryCapacity,
		PracticeCapacity:     out.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(out.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(out.PracticeInstructorID, ""),
		Version:              out.Version,
		CreatedAt:            utils.NullTimeWithDefault(out.CreatedAt, time.Now()),
		UpdatedAt:            utils.NullTimeWithDefault(out.UpdatedAt, time.Now()),
	}, nil
}

// DeleteClass implements repository.ClassRepository.
func (cr *classRepository) DeleteClass(ctx context.Context, classID int32) error {
	if err := cr.writeQueries.DeleteClass(ctx, classID); err != nil {
		return fmt.Errorf("failed to delete class: %w", err)
	}
	return nil
}

// GetClassesBySemester implements repository.ClassRepository.
func (cr *classRepository) GetClassesBySemester(ctx context.Context, semesterID int32) ([]*entity.Class, error) {
	results, err := cr.readQueries.GetClassesBySemester(ctx, semesterID)
	if err != nil {
		return nil, fmt.Errorf("failed to get classes by semester: %w", err)
	}

	classes := make([]*entity.Class, 0, len(results))
	for _, r := range results {
		classes = append(classes, &entity.Class{
			ClassID:              r.ClassID,
			SemesterID:           r.SemesterID,
			CourseID:             r.CourseID,
			SubjectID:            r.SubjectID,
			ClassSemester:        r.ClassSemester,
			GroupClass:           r.GroupClass,
			RoomID:               utils.NullInt32WithDefault(r.RoomID, 0),
			Language:             utils.NullStringWithDefault(r.Language, "Vietnamese"),
			ClassEnrollment:      r.ClassEnrollment,
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
			Version:              r.Version,
			CreatedAt:            utils.NullTimeWithDefault(r.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(r.UpdatedAt, time.Now()),
		})
	}
	return classes, nil
}

func (cr *classRepository) GetClassesByCourse(ctx context.Context, courseID int32) ([]*entity.Class, error) {
	results, err := cr.readQueries.GetClassesByCourse(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get classes by semester: %w", err)
	}

	classes := make([]*entity.Class, len(results))
	for i, r := range results {
		classes[i] = &entity.Class{
			ClassID:              r.ClassID,
			SemesterID:           r.SemesterID,
			CourseID:             r.CourseID,
			SubjectID:            r.SubjectID,
			ClassSemester:        r.ClassSemester,
			GroupClass:           r.GroupClass,
			RoomID:               utils.NullInt32WithDefault(r.RoomID, 0),
			Language:             utils.NullStringWithDefault(r.Language, "Vietnamese"),
			ClassEnrollment:      r.ClassEnrollment,
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
			Version:              r.Version,
			CreatedAt:            utils.NullTimeWithDefault(r.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(r.UpdatedAt, time.Now()),
		}
	}
	return classes, nil
}

// ListClasses implements repository.ClassRepository.
func (cr *classRepository) ListClasses(ctx context.Context) ([]*entity.Class, error) {
	rows, err := cr.readQueries.ListClasses(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list classes: %w", err)
	}

	classes := make([]*entity.Class, 0, len(rows))
	for _, r := range rows {
		classes = append(classes, &entity.Class{
			ClassID:              r.ClassID,
			SemesterID:           r.SemesterID,
			CourseID:             r.CourseID,
			SubjectID:            r.SubjectID,
			ClassSemester:        r.ClassSemester,
			GroupClass:           r.GroupClass,
			RoomID:               utils.NullInt32WithDefault(r.RoomID, 0),
			Language:             utils.NullStringWithDefault(r.Language, "Vietnamese"),
			ClassEnrollment:      r.ClassEnrollment,
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
			Version:              r.Version,
			CreatedAt:            utils.NullTimeWithDefault(r.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(r.UpdatedAt, time.Now()),
		})
	}
	return classes, nil
}

func (cr *classRepository) UpdateClassAddOneEnrollment(ctx context.Context, classID int32) (*entity.Class, error) {
	result, err := cr.writeQueries.UpdateClassAddOneEnrollment(ctx, classID)
	if err != nil {
		return nil, fmt.Errorf("failed to update practice capacity for class %d: %w", classID, err)
	}

	return &entity.Class{
		ClassID:              result.ClassID,
		SemesterID:           result.SemesterID,
		CourseID:             result.CourseID,
		ClassSemester:        result.ClassSemester,
		GroupClass:           result.GroupClass,
		RoomID:               utils.NullInt32WithDefault(result.RoomID, 0),
		Language:             utils.NullStringWithDefault(result.Language, "Vietnamese"),
		ClassEnrollment:      result.ClassEnrollment,
		TheoryLecturer:       utils.NullStringWithDefault(result.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(result.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(result.PracticeRoomID, 0),
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(result.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(result.PracticeInstructorID, ""),
		Version:              result.Version,
		CreatedAt:            utils.NullTimeWithDefault(result.CreatedAt, time.Now()),
		UpdatedAt:            utils.NullTimeWithDefault(result.UpdatedAt, time.Now()),
	}, nil
}

// UpdateClass implements repository.ClassRepository.
func (cr *classRepository) UpdateClass(ctx context.Context, class *entity.Class) (*entity.Class, error) {
	result, err := cr.writeQueries.UpdateClass(ctx, sqlc.UpdateClassParams{
		ClassID:              class.ClassID,
		SemesterID:           class.SemesterID,
		CourseID:             class.CourseID,
		SubjectID:            class.SubjectID,
		ClassSemester:        class.ClassSemester,
		GroupClass:           class.GroupClass,
		RoomID:               utils.ToNullInt32(&class.RoomID),
		Language:             utils.ToNullString(&class.Language),
		TheoryLecturer:       utils.ToNullString(&class.TheoryLecturer),
		PracticeLecturer:     utils.ToNullString(&class.PracticeLecturer),
		PracticeRoomID:       utils.ToNullInt32(&class.PracticeRoomID),
		TheoryCapacity:       class.TheoryCapacity,
		PracticeCapacity:     class.PracticeCapacity,
		TheoryInstructorID:   utils.ToNullString(&class.TheoryInstructorID),
		PracticeInstructorID: utils.ToNullString(&class.PracticeInstructorID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update instructor for class %d: %w", class.ClassID, err)
	}

	return &entity.Class{
		ClassID:              result.ClassID,
		SemesterID:           result.SemesterID,
		CourseID:             result.CourseID,
		ClassSemester:        result.ClassSemester,
		GroupClass:           result.GroupClass,
		RoomID:               utils.NullInt32WithDefault(result.RoomID, 0),
		Language:             utils.NullStringWithDefault(result.Language, "Vietnamese"),
		ClassEnrollment:      result.ClassEnrollment,
		TheoryLecturer:       utils.NullStringWithDefault(result.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(result.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(result.PracticeRoomID, 0),
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(result.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(result.PracticeInstructorID, ""),
		Version:              result.Version,
		CreatedAt:            utils.NullTimeWithDefault(result.CreatedAt, time.Now()),
		UpdatedAt:            utils.NullTimeWithDefault(result.UpdatedAt, time.Now()),
	}, nil
}

func (cr *classRepository) GetClassFact(ctx context.Context, classID int32) (*entity.ClassFact, error) {
	result, err := cr.readQueries.GetClassFact(ctx, classID)
	if err != nil {
		return nil, fmt.Errorf("failed to get class fact by id: %w", err)
	}

	return &entity.ClassFact{
		ClassID:         result.ClassID,
		ClassEnrollment: result.ClassEnrollment,
		TheoryCapacity:  result.TheoryCapacity,
		PracticeCapacity: result.PracticeCapacity,
		Version:         result.Version,
		SubjectID:       result.SubjectID,
		SubjectCredits:  result.SubjectCredit,
		SubjectLevel:    result.SubjectLevel,
	}, nil
}


// GetClassWithDetails implements repository.ClassRepository.
func (cr *classRepository) GetClassWithDetails(ctx context.Context, classID int32) (*entity.ClassDetails, error) {
	// Use GetClassByID which returns the full class entity
	result, err := cr.readQueries.GetClassDetails(ctx, classID)
	if err != nil {
		return nil, fmt.Errorf("failed to get class details: %w", err)
	}

	return &entity.ClassDetails{
		ClassID:              result.ClassID,
		SemesterID:           result.SemesterID,
		CourseID:             result.CourseID,
		SubjectID:            result.SubjectID,
		SubjectName:          result.SubjectName,
		SubjectCredits:       int32(result.SubjectCredit),
		ClassSemester:        result.ClassSemester,
		GroupClass:           result.GroupClass,
		RoomID:               utils.NullInt32WithDefault(result.RoomID, 0),
		Language:             utils.NullStringWithDefault(result.Language, "Vietnamese"),
		ClassEnrollment:      result.ClassEnrollment,
		TheoryLecturer:       utils.NullStringWithDefault(result.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(result.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(result.PracticeRoomID, 0),
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(result.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(result.PracticeInstructorID, ""),
		Version:              result.Version,
		CreatedAt:            utils.NullTimeWithDefault(result.CreatedAt, time.Now()),
		UpdatedAt:            utils.NullTimeWithDefault(result.UpdatedAt, time.Now()),
	}, nil
}

func NewClassRepository(writeDB *sql.DB, readDB *sql.DB) repository.ClassRepository {
	return &classRepository{
		writeDB:      writeDB,
		readDB:       readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}