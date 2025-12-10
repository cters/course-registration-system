-- name: CheckUserRegisteredCourse :one
SELECT COUNT(*) 
FROM go_registration 
WHERE student_id = $1 AND class_id = $2 AND registration_status = 'success';

-- name: CreateRegistration :one
INSERT INTO go_registration (student_id, class_id, period_id, course_id, group_class)
VALUES ($1, $2, $3, $4, $5)
RETURNING
  registration_id,
  student_id,
  class_id,
  period_id,
  course_id,
  group_class,
  registration_status,
  registration_date;

-- name: DeleteRegistration :exec
DELETE FROM go_registration
WHERE registration_id = $1;

-- name: UpdateRegistrationStatus :exec
UPDATE go_registration
SET registration_status = $2
WHERE registration_id = $1;

-- name: UpdateRegistrationStatusByClassIDAndStudentID :one
UPDATE go_registration
SET registration_status = $3
WHERE class_id = $1 AND student_id = $2
RETURNING registration_id, student_id, class_id, registration_status, registration_date;

-- name: ChangeCourse :exec
UPDATE go_registration
SET class_id = $3
WHERE class_id = $1 AND student_id = $2;

-- name: GetRegistrationByID :one
SELECT registration_id, student_id, class_id, registration_status, registration_date
FROM go_registration
WHERE registration_id = $1;

-- name: ListRegistrationsByStatus :many
SELECT
  registration_id,
  student_id,
  class_id,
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
  class_id,
  registration_status,
  registration_date
FROM go_registration
WHERE student_id = $1;

-- name: GetSuccessfulRegistrationsClassIdsByStudentId :many
SELECT class_id
FROM go_registration
WHERE student_id = $1 AND registration_status = 'success';

-- name: GetRegistrationByPeriodId :many
SELECT
  registration_id,
  student_id,
  class_id,
  registration_status,
  registration_date
FROM go_registration
WHERE period_id = $1;

-- name: GetRegistrationsByStudentIdAndPeriodId :many
SELECT
  registration_id,
  student_id,
  class_id,
  period_id,
  course_id,
  group_class,
  registration_status,
  registration_date
FROM go_registration
WHERE student_id = $1 AND period_id = $2
ORDER BY registration_date DESC;
