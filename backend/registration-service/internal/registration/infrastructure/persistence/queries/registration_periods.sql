-- name: GetRegistrationPeriods :many
SELECT p.*, s.semester_code, s.semester_name
FROM go_registration_periods as p
JOIN go_semester as s ON p.semester_id = s.semester_id;

-- name: GetRegistrationPeriodsByActive :many
SELECT p.*, s.semester_code, s.semester_name
FROM go_registration_periods as p
JOIN go_semester as s ON p.semester_id = s.semester_id
WHERE p.is_active = $1;

-- name: GetRegistrationPeriodsFiltered :many
SELECT p.*, s.semester_code, s.semester_name
FROM go_registration_periods as p
JOIN go_semester as s ON p.semester_id = s.semester_id
WHERE (sqlc.narg('semester_id')::int4 IS NULL OR p.semester_id = sqlc.narg('semester_id')::int4)
  AND (sqlc.narg('is_active')::boolean IS NULL OR p.is_active = sqlc.narg('is_active')::boolean)
ORDER BY p.start_date DESC
LIMIT $1 OFFSET $2;

-- name: CountRegistrationPeriodsFiltered :one
SELECT COUNT(*)
FROM go_registration_periods as p
JOIN go_semester as s ON p.semester_id = s.semester_id
WHERE (sqlc.narg('semester_id')::int4 IS NULL OR p.semester_id = sqlc.narg('semester_id')::int4)
  AND (sqlc.narg('is_active')::boolean IS NULL OR p.is_active = sqlc.narg('is_active')::boolean);

-- name: GetRegistrationPeriodById :one
SELECT * FROM go_registration_periods WHERE period_id = $1;

-- name: CreateRegistrationPeriod :one
INSERT INTO go_registration_periods (semester_id, period_name, period_description, start_date, end_date, is_active) 
VALUES ($1, $2, $3, $4, $5, $6) 
RETURNING period_id, semester_id, period_name, period_description, start_date, end_date, is_active, created_at, updated_at;

-- name: SetRegistrationPeriodActive :exec
UPDATE go_registration_periods
SET is_active = $2, updated_at = CURRENT_TIMESTAMP
WHERE period_id = $1;