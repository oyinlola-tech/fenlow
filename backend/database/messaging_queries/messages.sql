-- name: CreateWorkspaceMessage :one
INSERT INTO workspace_messages(workspace_id, sender_id, client_id, body, encrypted, conversation_id, sequence)
VALUES ($1, $2, $3, $4, true, $5, $6)
ON CONFLICT (workspace_id, sender_id, client_id) DO NOTHING
RETURNING *;

-- name: GetWorkspaceMessageByClientID :one
SELECT * FROM workspace_messages
WHERE workspace_id = $1 AND sender_id = $2 AND client_id = $3;

-- name: ListWorkspaceMessages :many
SELECT * FROM workspace_messages WHERE workspace_id = $1
ORDER BY created_at DESC, id DESC LIMIT 100;

-- name: LockUnencryptedMessages :many
SELECT * FROM workspace_messages WHERE encrypted = false
ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED;

-- name: EncryptStoredMessage :exec
UPDATE workspace_messages SET body = $2, encrypted = true
WHERE id = $1 AND encrypted = false;
