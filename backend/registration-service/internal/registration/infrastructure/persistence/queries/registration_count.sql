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

-- name: BulkIncrementRegistrationCounts :many
-- RETURNING surfaces which class_ids had a slot successfully reserved.
WITH input(class_id, theory_capacity) AS (
    SELECT
        unnest(@class_ids::int[]),
        unnest(@theory_capacities::int[])
),
insert_new AS (
    INSERT INTO go_registration_count (class_id, registration_count)
    SELECT class_id, 1 FROM input
    ON CONFLICT (class_id) DO NOTHING
    RETURNING class_id
),
update_existing AS (
    UPDATE go_registration_count rc
    SET registration_count = rc.registration_count + 1
    FROM input i
    WHERE rc.class_id = i.class_id
      AND rc.registration_count < i.theory_capacity
      AND NOT EXISTS (SELECT 1 FROM insert_new n WHERE n.class_id = rc.class_id)
    RETURNING rc.class_id
)
SELECT class_id FROM insert_new
UNION ALL
SELECT class_id FROM update_existing;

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
