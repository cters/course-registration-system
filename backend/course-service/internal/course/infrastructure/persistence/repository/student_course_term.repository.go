package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
)

type studentCourseTermRepository struct {
	writeDB *sql.DB
	readDB  *sql.DB
}

func NewStudentCourseTermRepository(writeDB, readDB *sql.DB) repository.StudentCourseTermRepository {
	return &studentCourseTermRepository{
		writeDB: writeDB,
		readDB:  readDB,
	}
}

func (r *studentCourseTermRepository) Create(ctx context.Context, sct *entity.StudentCourseTerm) error {
	query := `
		INSERT INTO go_student_course_term (
			student_id, course_id, subject_id, class_id, semester_id,
			registration_date, grade, status, credits_earned
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
	`
	_, err := r.writeDB.ExecContext(ctx, query,
		sct.StudentID, sct.CourseID, sct.SubjectID, sct.ClassID, sct.SemesterID,
		sct.RegistrationDate, sct.Grade, sct.Status, sct.CreditsEarned,
	)
	if err != nil {
		return fmt.Errorf("failed to create student course term: %w", err)
	}
	return nil
}

func (r *studentCourseTermRepository) FindByID(ctx context.Context, id int) (*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE id = $1
	`
	row := r.readDB.QueryRowContext(ctx, query, id)

	var sct entity.StudentCourseTerm
	err := row.Scan(
		&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
		&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
		&sct.CreatedAt, &sct.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("student course term not found")
		}
		return nil, fmt.Errorf("failed to find student course term: %w", err)
	}
	return &sct, nil
}

func (r *studentCourseTermRepository) FindByStudentAndCourseInSemester(ctx context.Context, studentID string, courseID int, semesterID int) (*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE student_id = $1 AND course_id = $2 AND semester_id = $3
	`
	row := r.readDB.QueryRowContext(ctx, query, studentID, courseID, semesterID)

	var sct entity.StudentCourseTerm
	err := row.Scan(
		&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
		&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
		&sct.CreatedAt, &sct.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("student course term not found")
		}
		return nil, fmt.Errorf("failed to find student course term: %w", err)
	}
	return &sct, nil
}

func (r *studentCourseTermRepository) FindByStudentInSemester(ctx context.Context, studentID string, semesterID int) ([]*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE student_id = $1 AND semester_id = $2
		ORDER BY registration_date DESC
	`
	rows, err := r.readDB.QueryContext(ctx, query, studentID, semesterID)
	if err != nil {
		return nil, fmt.Errorf("failed to find student courses: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) FindByStudentID(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE student_id = $1
		ORDER BY semester_id DESC, registration_date DESC
	`
	rows, err := r.readDB.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to find student course history: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) FindByCourseID(ctx context.Context, courseID int) ([]*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE course_id = $1
		ORDER BY registration_date DESC
	`
	rows, err := r.readDB.QueryContext(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to find course students: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) FindByStudentStatusAndGrade(ctx context.Context, studentID string) ([]*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE student_id = $1 AND status = 'completed' AND grade >= 3.0
		ORDER BY semester_id DESC
	`
	rows, err := r.readDB.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to find student passed courses: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) Update(ctx context.Context, sct *entity.StudentCourseTerm) error {
	query := `
		UPDATE go_student_course_term
		SET grade = $2, status = $3, credits_earned = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.writeDB.ExecContext(ctx, query,
		sct.ID, sct.Grade, sct.Status, sct.CreditsEarned,
	)
	if err != nil {
		return fmt.Errorf("failed to update student course term: %w", err)
	}
	return nil
}

func (r *studentCourseTermRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM go_student_course_term WHERE id = $1`
	_, err := r.writeDB.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete student course term: %w", err)
	}
	return nil
}

func (r *studentCourseTermRepository) CheckIfStudentTakeCourse(ctx context.Context, studentID string, courseID int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM go_student_course_term
			WHERE student_id = $1 AND course_id = $2
		) AS taken
	`
	var taken bool
	err := r.readDB.QueryRowContext(ctx, query, studentID, courseID).Scan(&taken)
	if err != nil {
		return false, fmt.Errorf("failed to check student course: %w", err)
	}
	return taken, nil
}

func (r *studentCourseTermRepository) FindStudentCourseHistory(ctx context.Context, studentID string, courseID int) ([]*entity.StudentCourseTerm, error) {
	query := `
		SELECT id, student_id, course_id, subject_id, class_id, semester_id,
		       registration_date, grade, status, credits_earned,
		       created_at, updated_at
		FROM go_student_course_term
		WHERE student_id = $1 AND course_id = $2
		ORDER BY semester_id DESC
	`
	rows, err := r.readDB.QueryContext(ctx, query, studentID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to find student course history: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) CheckIfStudentTakesSubject(ctx context.Context, studentID string, subjectID string) (bool, error) {
	query := `
SELECT EXISTS(
SELECT 1 FROM go_student_course_term
WHERE student_id = $1 AND subject_id = $2
)
`
	var taken bool
	err := r.readDB.QueryRowContext(ctx, query, studentID, subjectID).Scan(&taken)
	if err != nil {
		return false, fmt.Errorf("failed to check student subject: %w", err)
	}
	return taken, nil
}

func (r *studentCourseTermRepository) FindBySubjectID(ctx context.Context, subjectID string) ([]*entity.StudentCourseTerm, error) {
	query := `
SELECT id, student_id, course_id, subject_id, class_id, semester_id,
       registration_date, grade, status, credits_earned,
       created_at, updated_at
FROM go_student_course_term
WHERE subject_id = $1
ORDER BY registration_date DESC
`
	rows, err := r.readDB.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to find subject students: %w", err)
	}
	defer rows.Close()

	var result []*entity.StudentCourseTerm
	for rows.Next() {
		var sct entity.StudentCourseTerm
		err = rows.Scan(
			&sct.ID, &sct.StudentID, &sct.CourseID, &sct.SubjectID, &sct.ClassID, &sct.SemesterID,
			&sct.RegistrationDate, &sct.Grade, &sct.Status, &sct.CreditsEarned,
			&sct.CreatedAt, &sct.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan student course: %w", err)
		}
		result = append(result, &sct)
	}
	return result, rows.Err()
}

func (r *studentCourseTermRepository) GetStudentTotalCreditsEarned(ctx context.Context, studentID string) (float64, error) {
	query := `
SELECT COALESCE(SUM(s.subject_credit), 0)
FROM go_student_course_term sct
INNER JOIN go_course c ON sct.course_id = c.course_id
INNER JOIN go_subject s ON sct.subject_id = s.subject_id
WHERE sct.student_id = $1 AND sct.status = 'completed'
`
	var totalCredits float64
	err := r.readDB.QueryRowContext(ctx, query, studentID).Scan(&totalCredits)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total credits: %w", err)
	}
	return totalCredits, nil
}

func (r *studentCourseTermRepository) HasStudentPassedSubject(ctx context.Context, studentID string, subjectID string) (bool, error) {
	query := `
SELECT EXISTS(
SELECT 1 FROM go_student_course_term
WHERE student_id = $1 AND subject_id = $2 AND status = 'completed' AND grade >= 3.0
)
`
	var passed bool
	err := r.readDB.QueryRowContext(ctx, query, studentID, subjectID).Scan(&passed)
	if err != nil {
		return false, fmt.Errorf("failed to check if student passed subject: %w", err)
	}
	return passed, nil
}

// GetStudentPassedSubjectsWithBitmaskIndex returns all passed subjects with their bitmask indices
// This is used to compute the StudentPassedMask for O(1) prerequisite checking
func (r *studentCourseTermRepository) GetStudentPassedSubjectsWithBitmaskIndex(ctx context.Context, studentID string) ([]repository.PassedSubjectInfo, error) {
	query := `
SELECT DISTINCT s.subject_id, s.bitmask_index, s.subject_credit
FROM go_student_course_term sct
INNER JOIN go_subject s ON sct.subject_id = s.subject_id
WHERE sct.student_id = $1 
  AND sct.status = 'completed' 
  AND sct.grade >= 4.0
  AND s.bitmask_index IS NOT NULL
ORDER BY s.bitmask_index
`
	rows, err := r.readDB.QueryContext(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get student passed subjects: %w", err)
	}
	defer rows.Close()

	var result []repository.PassedSubjectInfo
	for rows.Next() {
		var info repository.PassedSubjectInfo
		err = rows.Scan(&info.SubjectID, &info.BitmaskIndex, &info.Credits)
		if err != nil {
			return nil, fmt.Errorf("failed to scan passed subject: %w", err)
		}
		result = append(result, info)
	}
	return result, rows.Err()
}
