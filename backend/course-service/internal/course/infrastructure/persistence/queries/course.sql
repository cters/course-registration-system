-- name: GetCourseById :one
SELECT course_id, subject_id, course_term, course_max_slot, course_current_slot FROM go_course WHERE course_id = $1;

-- name: GetCourseBySubjectIdAndTerm :many
SELECT course_id, subject_id, course_term, course_max_slot, course_current_slot FROM go_course WHERE subject_id = $1 AND course_term = $2;

-- name: ListCoursesByTerm :many
SELECT * FROM go_course 
WHERE course_term = $1
ORDER BY subject_id;

-- name: UpdateCourseById :one
UPDATE go_course
SET 
    subject_id = COALESCE($1, subject_id),
    course_term = COALESCE($2, course_term),
    course_max_slot = COALESCE($3, course_max_slot),
    course_current_slot = COALESCE($4, course_current_slot),
    course_updated_at = NOW()
WHERE course_id = $5
RETURNING *;

-- name: AddCourse :one
INSERT INTO go_course (subject_id, course_term, course_max_slot, course_created_at, course_updated_at) 
VALUES ($1, $2, $3, NOW(), NOW()) 
RETURNING course_id;

-- name: DeleteCourseById :execresult
DELETE FROM go_course WHERE course_id = $1;

-- name: CheckCourseExist :one
SELECT COUNT(*) FROM go_course WHERE course_id = $1;

-- name: CheckCourseBySubjectIdAndTerm :one
SELECT COUNT(*) FROM go_course WHERE subject_id = $1 AND course_term = $2;

-- name: UpdateCourseSlot :one
UPDATE go_course 
SET course_current_slot = $2 
WHERE course_id = $1 
RETURNING course_id, course_current_slot, course_max_slot;

-- name: UpdateCourseSlotIncrement :one
UPDATE go_course
SET course_current_slot = course_current_slot + 1
WHERE course_id = $1
RETURNING course_id, subject_id, course_term, course_current_slot, course_max_slot;