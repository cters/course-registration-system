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
-- NEW: Update registration with optimistic locking on version
-- Used in: ChangeClassRefactored (PHASE 2: update with version check)
-- Returns: registration_id if updated, errors if version mismatch
-- Parameters:
--   $1: registration_id
--   $2: new_class_id
--   $3: new_subject_credits
--   $4: new_subject_id
--   $5: old_version (for optimistic locking)
UPDATE go_registration
SET
    class_id = $2,
    subject_credits = $3,
    subject_id = $4,
    version = version + 1,
    updated_at = NOW()
WHERE registration_id = $1 AND version = $5
RETURNING registration_id;

-- name: GetRegistrationByID :one
SELECT registration_id, student_id, class_id, registration_status, registration_date
FROM go_registration
WHERE registration_id = $1;

-- name: GetRegistrationByClassIdAndStudentId :one
-- NEW: Fetch registration by class and student (used in Withdraw, ChangeClass)
-- Used in: WithdrawRefactored, ChangeClassRefactored
SELECT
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
    registration_date
FROM go_registration
WHERE class_id = $1 AND student_id = $2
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
WHERE student_id = $1 AND period_id = $2
ORDER BY registration_date DESC;
