-- name: GetCourseById :one
SELECT course_id, subject_id, course_semester, course_max_slot, course_current_slot FROM go_course WHERE course_id = $1;

-- name: GetFullCourseInfoById :one
SELECT 
    c.course_id,
    c.course_semester,
    c.course_max_slot,
    c.course_current_slot,
    s.subject_id,
    s.subject_title,
    s.subject_credit,
    s.subject_note
FROM go_course c
JOIN go_subject s ON c.subject_id = s.subject_id
WHERE c.course_id = $1;

-- name: GetCourseBySubjectIdAndTerm :many
SELECT course_id, subject_id, course_semester, course_max_slot, course_current_slot 
FROM go_course 
WHERE subject_id ILIKE '%' || CAST($1 AS TEXT) || '%'
AND course_semester = $2;

-- name: ListCoursesByTerm :many
SELECT * FROM go_course 
WHERE course_semester = $1
ORDER BY subject_id;

-- name: UpdateCourseById :one
UPDATE go_course
SET 
    subject_id = COALESCE($1, subject_id),
    course_semester = COALESCE($2, course_semester),
    course_max_slot = COALESCE($3, course_max_slot),
    course_current_slot = COALESCE($4, course_current_slot),
    course_updated_at = NOW()
WHERE course_id = $5
RETURNING *;

-- name: AddCourse :one
INSERT INTO go_course (subject_id, course_semester, course_current_slot, course_max_slot, course_created_at, course_updated_at) 
VALUES ($1, $2, $3, $4, NOW(), NOW()) 
RETURNING course_id;

-- name: DeleteCourseById :execresult
DELETE FROM go_course WHERE course_id = $1;

-- name: CheckCourseExist :one
SELECT COUNT(*) FROM go_course WHERE course_id = $1;

-- name: CheckCourseBySubjectIdAndTerm :one
SELECT COUNT(*) FROM go_course WHERE subject_id = $1 AND course_semester = $2;

-- name: UpdateCourseSlot :one
UPDATE go_course 
SET course_current_slot = $2 
WHERE course_id = $1 
RETURNING course_id, course_current_slot, course_max_slot;

-- name: UpdateCourseSlotIncrement :one
UPDATE go_course
SET course_current_slot = course_current_slot + 1
WHERE course_id = $1
RETURNING course_id, subject_id, course_semester, course_current_slot, course_max_slot;