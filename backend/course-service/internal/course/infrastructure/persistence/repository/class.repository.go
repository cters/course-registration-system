package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/bitmask"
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
		TheoryLecturer:       utils.NullStringWithDefault(out.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(out.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(out.PracticeRoomID, 0),
		TheoryCapacity:       out.TheoryCapacity,
		PracticeCapacity:     out.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(out.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(out.PracticeInstructorID, ""),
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
		TheoryLecturer:       utils.NullStringWithDefault(out.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(out.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(out.PracticeRoomID, 0),
		TheoryCapacity:       out.TheoryCapacity,
		PracticeCapacity:     out.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(out.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(out.PracticeInstructorID, ""),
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
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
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
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
			CreatedAt:            utils.NullTimeWithDefault(r.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(r.UpdatedAt, time.Now()),
		}
	}
	return classes, nil
}

// GetClassesWithSchedulesByCourse implements repository.ClassRepository.
func (cr *classRepository) GetClassesWithSchedulesByCourse(ctx context.Context, courseID int32) ([]*entity.ClassWithSchedules, error) {
	results, err := cr.readQueries.GetClassesWithSchedulesByCourse(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get classes with schedules by course: %w", err)
	}

	classesWithSchedules := make([]*entity.ClassWithSchedules, 0, len(results))
	for _, row := range results {
		// Create class entity from row data
		classEntity := &entity.Class{
			ClassID:              row.ClassID,
			SemesterID:           row.SemesterID,
			CourseID:             row.CourseID,
			SubjectID:            row.SubjectID,
			ClassSemester:        row.ClassSemester,
			GroupClass:           row.GroupClass,
			RoomID:               utils.NullInt32WithDefault(row.RoomID, 0),
			Language:             utils.NullStringWithDefault(row.Language, "Vietnamese"),
			TheoryLecturer:       utils.NullStringWithDefault(row.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(row.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(row.PracticeRoomID, 0),
			TheoryCapacity:       row.TheoryCapacity,
			PracticeCapacity:     row.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(row.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(row.PracticeInstructorID, ""),
			CreatedAt:            utils.NullTimeWithDefault(row.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(row.UpdatedAt, time.Now()),
		}

		// Create schedule entity if schedule data exists (NULL check for LEFT JOIN result)
		var scheduleEntity *entity.Schedule
		if row.ScheduleID.Valid {
			scheduleEntity = &entity.Schedule{
				ScheduleID:   row.ScheduleID.Int32,
				ClassID:      row.ScheduleClassID.Int32,
				SubjectID:    row.ScheduleSubjectID.String,
				ClassGroup:   row.ClassGroup.String,
				DayOfWeek:    row.DayOfWeek.Int16,
				PeriodStart:  row.PeriodStart.Int16,
				PeriodEnd:    row.PeriodEnd.Int16,
				RoomID:       row.ScheduleRoomID.Int32,
				Campus:       row.Campus.String,
				Weeks:        row.Weeks.String,
				WeeksMask:    row.WeeksMask.Int64, // Direct bitmask passthrough
				RoomName:     row.RoomName.String,
				RoomBuilding: row.RoomBuilding.String,
				SubjectTitle: row.SubjectTitle,
			}
		}

		classesWithSchedules = append(classesWithSchedules, &entity.ClassWithSchedules{
			Class:    classEntity,
			Schedule: scheduleEntity,
		})
	}

	return classesWithSchedules, nil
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
			TheoryLecturer:       utils.NullStringWithDefault(r.TheoryLecturer, ""),
			PracticeLecturer:     utils.NullStringWithDefault(r.PracticeLecturer, ""),
			PracticeRoomID:       utils.NullInt32WithDefault(r.PracticeRoomID, 0),
			TheoryCapacity:       r.TheoryCapacity,
			PracticeCapacity:     r.PracticeCapacity,
			TheoryInstructorID:   utils.NullStringWithDefault(r.TheoryInstructorID, ""),
			PracticeInstructorID: utils.NullStringWithDefault(r.PracticeInstructorID, ""),
			CreatedAt:            utils.NullTimeWithDefault(r.CreatedAt, time.Now()),
			UpdatedAt:            utils.NullTimeWithDefault(r.UpdatedAt, time.Now()),
		})
	}
	return classes, nil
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
		TheoryLecturer:       utils.NullStringWithDefault(result.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(result.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(result.PracticeRoomID, 0),
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(result.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(result.PracticeInstructorID, ""),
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
		ClassID:          result.ClassID,
		TheoryCapacity:   result.TheoryCapacity,
		PracticeCapacity: result.PracticeCapacity,
		SubjectID:        result.SubjectID,
		SubjectCredits:   result.SubjectCredit,
		SubjectLevel:     result.SubjectLevel,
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
		TheoryLecturer:       utils.NullStringWithDefault(result.TheoryLecturer, ""),
		PracticeLecturer:     utils.NullStringWithDefault(result.PracticeLecturer, ""),
		PracticeRoomID:       utils.NullInt32WithDefault(result.PracticeRoomID, 0),
		TheoryCapacity:       result.TheoryCapacity,
		PracticeCapacity:     result.PracticeCapacity,
		TheoryInstructorID:   utils.NullStringWithDefault(result.TheoryInstructorID, ""),
		PracticeInstructorID: utils.NullStringWithDefault(result.PracticeInstructorID, ""),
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

// GetSubjectsBitmaskByClassIDs returns the combined bitmask of subjects from given class IDs
// This is used to compute RegisteringSubjectsMask for parallel prerequisite checking
func (cr *classRepository) GetSubjectsBitmaskByClassIDs(ctx context.Context, classIDs []int32) (*repository.SubjectsMaskResult, error) {
	if len(classIDs) == 0 {
		return &repository.SubjectsMaskResult{
			SubjectsMask: nil,
			SubjectIDs:   []string{},
		}, nil
	}

	// Query to get distinct subjects with their bitmask indices from the given classes
	query := `
SELECT DISTINCT s.subject_id, s.bitmask_index
FROM go_class c
INNER JOIN go_subject s ON c.subject_id = s.subject_id
WHERE c.class_id = ANY($1) AND s.bitmask_index IS NOT NULL
ORDER BY s.bitmask_index
`
	rows, err := cr.readDB.QueryContext(ctx, query, pq.Array(classIDs))
	if err != nil {
		return nil, fmt.Errorf("failed to get subjects by class IDs: %w", err)
	}
	defer rows.Close()

	result := &repository.SubjectsMaskResult{
		SubjectsMask: nil,
		SubjectIDs:   make([]string, 0),
	}

	for rows.Next() {
		var subjectID string
		var bitmaskIndex int16
		if err := rows.Scan(&subjectID, &bitmaskIndex); err != nil {
			return nil, fmt.Errorf("failed to scan subject: %w", err)
		}

		if bitmaskIndex >= 0 {
			result.SubjectsMask = bitmask.Set(bitmask.Mask(result.SubjectsMask), int(bitmaskIndex))
			result.SubjectIDs = append(result.SubjectIDs, subjectID)
		}
	}

	return result, rows.Err()
}
