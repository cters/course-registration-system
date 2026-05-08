-- name: CreateStudentCourseTerm :exec
INSERT INTO go_student_course_term (
    student_id, course_id, class_id, semester_id,
    registration_date, grade, status, subject_credits 
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
);

-- name: GetStudentCourseTermByID :one
SELECT * FROM go_student_course_term WHERE id = $1;

-- name: GetStudentCourseTermByStudentAndCourse :one
SELECT * FROM go_student_course_term
WHERE student_id = $1 AND course_id = $2 AND semester_id = $3;

-- name: GetStudentCoursesInSemester :many
SELECT * FROM go_student_course_term
WHERE student_id = $1 AND semester_id = $2
ORDER BY registration_date DESC;

-- name: GetStudentCourseHistory :many
SELECT * FROM go_student_course_term
WHERE student_id = $1
ORDER BY semester_id DESC, registration_date DESC;

-- name: GetCourseStudents :many
SELECT * FROM go_student_course_term
WHERE course_id = $1
ORDER BY registration_date DESC;

-- name: GetStudentPassedCourses :many
SELECT * FROM go_student_course_term
WHERE student_id = $1 AND status = 'completed' AND grade >= 3.0
ORDER BY semester_id DESC;

-- name: UpdateStudentCourseTerm :exec
UPDATE go_student_course_term
SET grade = $2, status = $3, subject_credits = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: DeleteStudentCourseTerm :exec
DELETE FROM go_student_course_term WHERE id = $1;

-- name: CheckStudentTakeCourse :one
SELECT EXISTS(
    SELECT 1 FROM go_student_course_term
    WHERE student_id = $1 AND course_id = $2
) AS taken;

-- name: CountStudentCreditsInSemester :one
SELECT COALESCE(SUM(CAST(subject_credits AS DECIMAL)), 0) as total_credits
FROM go_student_course_term
WHERE student_id = $1 AND semester_id = $2 AND status = 'completed';

-- name: GetStudentAccumulatedCredits :one
SELECT COALESCE(SUM(CAST(subject_credits AS DECIMAL)), 0) as accumulated_credits
FROM go_student_course_term
WHERE student_id = $1 AND status = 'completed';
