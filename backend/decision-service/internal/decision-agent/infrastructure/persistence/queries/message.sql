-- name: GetMessagesByConversationID :many
SELECT message_id, conversation_id, message_role, message_content, created_at, updated_at
FROM go_message
WHERE conversation_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: CreateMessage :one
INSERT INTO go_message (message_id, conversation_id, message_role, message_content)
VALUES ($1, $2, $3, $4)
RETURNING message_id, conversation_id, message_role, message_content, created_at, updated_at;

-- name: CreateConversation :one
INSERT INTO go_conversation (conversation_id, conversation_name)
VALUES ($1, $2)
RETURNING conversation_id, conversation_name, created_at, updated_at;
