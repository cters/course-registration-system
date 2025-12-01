-- name: CreateSemester :one
INSERT INTO go_semester (semester_code, semester_name, start_date, end_date, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at;

-- name: UpdateSemester :one
UPDATE go_semester
SET semester_code = $2, semester_name = $3, start_date = $4, end_date = $5, is_active = $6, updated_at = CURRENT_TIMESTAMP
WHERE semester_id = $1
RETURNING semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at;

-- name: GetAllSemesters :many
SELECT semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at
FROM go_semester
ORDER BY start_date DESC
LIMIT $1
OFFSET $2;

-- name: GetActiveSemester :one
SELECT semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at
FROM go_semester
WHERE is_active = TRUE
LIMIT 1;

-- name: DeactivateSemester :exec
UPDATE go_semester
SET is_active = FALSE, updated_at = CURRENT_TIMESTAMP
WHERE semester_id = $1;

-- name: DeleteSemester :exec
DELETE FROM go_semester
WHERE semester_id = $1;

-- name: FindSemesterWithInDateRange :many
SELECT semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at
FROM go_semester
WHERE $1 BETWEEN start_date AND end_date;

-- name: GetSemesterById :one
SELECT semester_id, semester_code, semester_name, start_date, end_date, is_active, created_at, updated_at
FROM go_semester
WHERE semester_id = $1;