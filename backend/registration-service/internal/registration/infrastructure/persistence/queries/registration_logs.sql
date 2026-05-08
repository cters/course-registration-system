-- name: CreateRegistrationLog :one
INSERT INTO go_registration_logs (registration_id, action, created_at)
VALUES ($1, $2, NOW())
RETURNING log_id, registration_id, action, created_at;

-- name: BulkCreateRegistrationLogs :exec
INSERT INTO go_registration_logs (registration_id, action, created_at)
SELECT unnest(@registration_ids::int[]), unnest(@actions::varchar[]), NOW();

-- name: DeleteRegistrationLogsByRegistrationID :exec
DELETE FROM go_registration_logs
WHERE registration_id = $1;

