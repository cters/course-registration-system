-- name: GetRegistrationPeriods :many
SELECT * FROM go_registration_periods;

-- name: GetRegistrationPeriodById :one
SELECT * FROM go_registration_periods WHERE period_id = $1;

-- name: CreateRegistrationPeriod :one
INSERT INTO go_registration_periods (semester_id, period_name, period_description, start_date, end_date, is_active) 
VALUES ($1, $2, $3, $4, $5, $6) 
RETURNING period_id, semester_id, period_name, period_description, start_date, end_date, is_active, created_at, updated_at;