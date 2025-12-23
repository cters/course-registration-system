-- name: GetCourseById :one
SELECT course_id, subject_id, semester_id FROM go_course WHERE course_id = $1;

-- name: GetFullCourseInfoById :one
SELECT 
    c.course_id,
    c.semester_id,
    s.subject_id,
    s.subject_title,
    s.subject_credit,
    s.subject_graduation_type,
    s.subject_required_accumulated_credit_ratio,
    s.subject_foreign_language_required,
    s.subject_note,
    s.subject_level
FROM go_course c
JOIN go_subject s ON c.subject_id = s.subject_id
WHERE c.course_id = $1;

-- name: GetCourseBySubjectIdAndTerm :many
SELECT
    c.course_id,
    c.subject_id,
    c.semester_id,
    s.subject_title,
    s.subject_credit
FROM go_course c
JOIN go_subject s
    ON c.subject_id = s.subject_id
WHERE c.subject_id ILIKE '%' || CAST($1 AS TEXT) || '%'
  AND c.semester_id = $2;

-- name: UpdateCourseById :one
UPDATE go_course
SET 
    subject_id = COALESCE($1, subject_id),
    semester_id = COALESCE($2, semester_id),
    course_updated_at = NOW()
WHERE course_id = $3
RETURNING *;

-- name: AddCourse :one
INSERT INTO go_course (subject_id, semester_id, course_created_at, course_updated_at) 
VALUES ($1, $2, NOW(), NOW()) 
RETURNING *;

-- name: DeleteCourseById :execresult
DELETE FROM go_course WHERE course_id = $1;

-- name: CheckCourseExist :one
SELECT COUNT(*) FROM go_course WHERE course_id = $1;

-- name: CheckCourseBySubjectIdAndTerm :one
SELECT COUNT(*) FROM go_course WHERE subject_id = $1 AND semester_id = $2;