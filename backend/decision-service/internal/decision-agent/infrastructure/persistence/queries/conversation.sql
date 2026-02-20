-- name: GetByID :one
SELECT conversation_id, conversation_name, created_at, updated_at
FROM go_conversation
WHERE conversation_id = $1;