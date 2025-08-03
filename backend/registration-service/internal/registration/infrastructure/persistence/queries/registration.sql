-- name: CheckUserRegisteredCourse :one
SELECT COUNT(*) 
FROM go_registration 
WHERE student_id = $1 AND course_id = $2 AND registration_status = 'success';

-- name: CreateRegistration :one
INSERT INTO go_registration (student_id, course_id, course_term)
VALUES ($1, $2, $3)
RETURNING
  registration_id,
  student_id,
  course_id,
  course_term,
  registration_status,
  registration_date;

-- name: DeleteRegistration :exec
DELETE FROM go_registration
WHERE registration_id = $1;

-- name: UpdateRegistrationStatus :exec
UPDATE go_registration
SET registration_status = $2
WHERE registration_id = $1;

-- name: UpdateRegistrationStatusByCourseIDAndStudentID :exec
UPDATE go_registration
SET registration_status = $3
WHERE course_id = $1 AND student_id = $2;

-- name: ChangeCourse :exec
UPDATE go_registration
SET course_id = $3
WHERE course_id = $1 AND student_id = $2;

-- name: GetRegistrationByID :one
SELECT registration_id, student_id, course_id, registration_status, registration_date
FROM go_registration
WHERE registration_id = $1;

-- name: ListRegistrationsByStatus :many
SELECT
  registration_id,
  student_id,
  course_id,
  registration_status,
  registration_date
FROM go_registration
WHERE registration_status = $1
ORDER BY registration_date DESC
LIMIT $2
OFFSET $3;

-- name: GetRegistrationsByStudentId :many
SELECT
  registration_id,
  student_id,
  course_id,
  registration_status,
  registration_date
FROM go_registration
WHERE student_id = $1;
