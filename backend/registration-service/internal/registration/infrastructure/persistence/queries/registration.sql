-- name: CheckUserRegisteredClass :one
SELECT EXISTS (
    SELECT 1 
    FROM go_registration 
    WHERE student_id = $1 
      AND class_id = $2 
      AND registration_status = 'success'
);

-- name: CheckUserRegisteredClassStrict :one
SELECT EXISTS (
    SELECT 1 
    FROM go_registration 
    WHERE student_id = $1 
      AND class_id = $2 
      AND registration_status IN ('success', 'pending')
);

-- name: CreateRegistration :one
INSERT INTO go_registration (
    student_id,
    class_id,
    period_id,
    course_id,
    group_class,
    subject_credits,
    subject_id,
    version,
    registration_status,
    registration_date
) VALUES ($1, $2, $3, $4, $5, $6, $7, 0, 'success', NOW())
RETURNING
  registration_id,
  student_id,
  class_id,
  period_id,
  course_id,
  group_class,
  subject_credits,
  subject_id,
  version,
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

-- name: ChangeClass :exec
UPDATE go_registration
SET class_id = $3
WHERE class_id = $1 AND student_id = $2;

-- name: UpdateRegistrationChangeClass :one
UPDATE go_registration
SET
    class_id = $2,
    version = version + 1,
    updated_at = NOW()
WHERE registration_id = $1 AND version = $3
RETURNING registration_id;

-- name: GetRegistrationByID :one
SELECT registration_id, student_id, class_id, registration_status, registration_date
FROM go_registration
WHERE registration_id = $1;

-- name: GetRegistrationByClassIdAndStudentId :one
SELECT
    r.registration_id,
    r.student_id,
    r.class_id,
    r.period_id,
    r.course_id,
    r.group_class,
    r.subject_credits,
    r.subject_id,
    r.version,
    r.registration_status,
    r.registration_date,
    p.semester_id
FROM go_registration r
JOIN go_registration_periods p ON r.period_id = p.period_id
WHERE r.class_id = $1 AND r.student_id = $2 AND r.registration_status = 'success'
LIMIT 1;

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
WHERE student_id = $1 AND period_id = $2 AND registration_status = 'success'
ORDER BY registration_date DESC;

-- name: BulkCreateRegistrations :many
INSERT INTO go_registration (
    student_id,
    class_id,
    period_id,
    course_id,
    group_class,
    subject_credits,
    subject_id,
    version,
    registration_status,
    registration_date
)
SELECT
    unnest(@student_ids::varchar[]),
    unnest(@class_ids::int[]),
    unnest(@period_ids::int[]),
    unnest(@course_ids::int[]),
    unnest(@group_classes::varchar[]),
    unnest(@subject_credits::smallint[]),
    unnest(@subject_ids::varchar[]),
    0,
    'success',
    NOW()
ON CONFLICT DO NOTHING
RETURNING
    registration_id,
    student_id,
    class_id,
    period_id,
    course_id,
    group_class,
    subject_credits,
    subject_id,
    version,
    registration_status,
    registration_date;
