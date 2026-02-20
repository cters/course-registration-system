-- ============================================================================
-- Decision Definitions Queries
-- ============================================================================

-- name: CreateDecisionDefinition :one
INSERT INTO decision_definitions (
    name, key, description, payload, payload_hash, payload_size,
    version_ts, etag, status, last_updated_by, last_updated_at,
    created_by, created_at, input_schema, output_schema
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
) RETURNING *;

-- name: UpdateDecisionDefinition :one
UPDATE decision_definitions SET
    name = $2,
    key = $3,
    description = $4,
    payload = $5,
    payload_hash = $6,
    payload_size = $7,
    version_ts = $8,
    etag = $9,
    status = $10,
    last_updated_by = $11,
    last_updated_at = $12,
    input_schema = $13,
    output_schema = $14
WHERE id = $1
RETURNING *;

-- name: GetDecisionDefinitionByName :one
SELECT * FROM decision_definitions WHERE name = $1;

-- name: GetDecisionDefinitionByKey :one
SELECT * FROM decision_definitions WHERE key = $1;

-- name: GetDecisionDefinitionByID :one
SELECT * FROM decision_definitions WHERE id = $1;

-- name: ListDecisionDefinitions :many
SELECT * FROM decision_definitions
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListDecisionDefinitionsByStatus :many
SELECT * FROM decision_definitions
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListDecisionDefinitionsBySearch :many
SELECT * FROM decision_definitions
WHERE name ILIKE '%' || $1 || '%'
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListDecisionDefinitionsByStatusAndSearch :many
SELECT * FROM decision_definitions
WHERE status = $1 AND name ILIKE '%' || $2 || '%'
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: ListDecisionDefinitionsByStatusAndKey :many
SELECT * FROM decision_definitions
WHERE status = $1 AND key = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: DeleteDecisionDefinition :exec
DELETE FROM decision_definitions WHERE name = $1;

-- name: ExistsDecisionDefinitionByName :one
SELECT EXISTS(SELECT 1 FROM decision_definitions WHERE name = $1);

-- name: ExistsDecisionDefinitionByKey :one
SELECT EXISTS(SELECT 1 FROM decision_definitions WHERE key = $1);

-- ============================================================================
-- Audit Log Queries
-- ============================================================================

-- name: CreateAuditLog :one
INSERT INTO decision_audit_log (
    decision_name, action, actor, before_hash, after_hash,
    before_payload, after_payload, reason, metadata, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetAuditLogByID :one
SELECT * FROM decision_audit_log WHERE id = $1;

-- name: ListAuditLogsByDecisionName :many
SELECT * FROM decision_audit_log
WHERE decision_name = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: FindPayloadByHash :one
SELECT after_payload FROM decision_audit_log
WHERE decision_name = $1 AND after_hash = $2
ORDER BY created_at DESC
LIMIT 1;

-- ============================================================================
-- Rollback Log Queries
-- ============================================================================

-- name: CreateRollbackLog :one
INSERT INTO decision_rollback_log (
    decision_name, rollback_from_hash, rollback_to_hash,
    rolled_back_by, reason, original_audit_id, metadata, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;

-- name: ListRollbackLogsByDecisionName :many
SELECT * FROM decision_rollback_log
WHERE decision_name = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
