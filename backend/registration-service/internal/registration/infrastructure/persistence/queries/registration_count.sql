-- ═══════════════════════════════════════════════════════════════════════════════
-- Shard-based registration count queries (5 shards per class)
-- ═══════════════════════════════════════════════════════════════════════════════

-- name: IncrementShardSlot :execrows
UPDATE go_registration_count
SET registration_count = registration_count + 1
WHERE class_id = $1
  AND shard_id = $2
  AND registration_count < max_capacity;

-- name: IncrementAnyAvailableShardSlot :execrows
-- Step 3 (Fallback): Reserve a slot in any shard that still has capacity.
-- Uses FOR UPDATE SKIP LOCKED to avoid blocking on contended shards.
UPDATE go_registration_count rc
SET registration_count = rc.registration_count + 1
FROM (
    SELECT inner_rc.class_id, inner_rc.shard_id
    FROM go_registration_count inner_rc
    WHERE inner_rc.class_id = $1 AND inner_rc.registration_count < inner_rc.max_capacity
    LIMIT 1
    FOR UPDATE SKIP LOCKED
) sub
WHERE rc.class_id = sub.class_id AND rc.shard_id = sub.shard_id;

-- name: DecrementAnyShardSlot :execrows
-- Release a slot from any shard that has registrations.
UPDATE go_registration_count rc
SET registration_count = rc.registration_count - 1
FROM (
    SELECT inner_rc.class_id, inner_rc.shard_id
    FROM go_registration_count inner_rc
    WHERE inner_rc.class_id = $1 AND inner_rc.registration_count > 0
    LIMIT 1
    FOR UPDATE SKIP LOCKED
) sub
WHERE rc.class_id = sub.class_id AND rc.shard_id = sub.shard_id;

-- name: GetTotalRegistrationCount :one
-- Sum registration_count across all shards for a class.
SELECT
    class_id,
    COALESCE(SUM(registration_count), 0)::int AS total_count
FROM go_registration_count
WHERE class_id = $1
GROUP BY class_id;

-- name: GetTotalRegistrationCounts :many
-- Sum registration_count across all shards for multiple classes.
SELECT
    class_id,
    COALESCE(SUM(registration_count), 0)::int AS total_count
FROM go_registration_count
WHERE class_id = ANY(@class_ids::int[])
GROUP BY class_id;

-- name: InitializeClassShards :exec
-- Create shards for a class, distributing total_capacity evenly.
-- Remainder is spread across the first shards (0..remainder-1).
INSERT INTO go_registration_count (class_id, shard_id, registration_count, max_capacity)
SELECT sqlc.arg(class_id)::int, s.id, 0,
    CASE
        WHEN s.id < (sqlc.arg(total_capacity)::int % sqlc.arg(num_shards)::int)
        THEN (sqlc.arg(total_capacity)::int / sqlc.arg(num_shards)::int) + 1
        ELSE sqlc.arg(total_capacity)::int / sqlc.arg(num_shards)::int
    END
FROM generate_series(0, sqlc.arg(num_shards)::int - 1) AS s(id)
ON CONFLICT (class_id, shard_id)
DO UPDATE SET max_capacity = EXCLUDED.max_capacity;
