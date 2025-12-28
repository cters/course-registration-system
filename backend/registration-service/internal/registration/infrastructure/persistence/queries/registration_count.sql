-- name: AtomicIncrementRegistrationCount :execrows
INSERT INTO go_registration_count (class_id, registration_count)
VALUES ($1, 1)
ON CONFLICT (class_id)
DO UPDATE
SET registration_count = go_registration_count.registration_count + 1
WHERE go_registration_count.registration_count < $2;

-- name: AtomicDecrementRegistrationCount :execrows
UPDATE go_registration_count
SET 
    registration_count = registration_count - 1,
    updated_at = NOW()
WHERE 
    class_id = $1
    AND registration_count > 0;

-- name: GetRegistrationCount :one
SELECT 
    class_id,
    registration_count
FROM go_registration_count
WHERE class_id = $1;

-- name: GetRegistrationCounts :many
SELECT 
    class_id,
    registration_count
FROM go_registration_count
WHERE class_id = ANY(@class_ids::int[]);

-- name: UpsertRegistrationCount :one
INSERT INTO go_registration_count (
    class_id,
    registration_count,
    created_at,
    updated_at
)
VALUES ($1, 0, NOW(), NOW())
ON CONFLICT (class_id) 
DO UPDATE 
SET updated_at = NOW()
RETURNING class_id;
