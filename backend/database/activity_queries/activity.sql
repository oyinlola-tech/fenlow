-- name: ListWorkspaceActivity :many
SELECT * FROM workspace_activity_events
WHERE workspace_id = sqlc.arg(workspace_id)
AND (created_at, id) < (sqlc.arg(before_time)::timestamptz, sqlc.arg(before_id)::uuid)
AND (sqlc.arg(action_filter)::text = '' OR action = sqlc.arg(action_filter)::text)
AND (sqlc.arg(target_filter)::text = '' OR target_id = NULLIF(sqlc.arg(target_filter)::text, '')::uuid)
ORDER BY created_at DESC, id DESC LIMIT 50;

-- name: ListClientAccess :many
SELECT * FROM client_access_events
WHERE workspace_id = sqlc.arg(workspace_id)
AND (created_at, id) < (sqlc.arg(before_time)::timestamptz, sqlc.arg(before_id)::uuid)
AND (sqlc.arg(share_filter)::text = '' OR share_id = NULLIF(sqlc.arg(share_filter)::text, '')::uuid)
AND (sqlc.arg(file_filter)::text = '' OR file_id = NULLIF(sqlc.arg(file_filter)::text, '')::uuid)
ORDER BY created_at DESC, id DESC LIMIT 50;

-- name: FindShareForAccess :one
SELECT id, workspace_id, expires_at, revoked_at, password_hash FROM share_links WHERE token_hash = $1;

-- name: GetAccessSession :one
SELECT * FROM delivery_access_sessions WHERE id = $1 AND share_id = $2 AND expires_at > now();

-- name: CreateAccessSession :one
INSERT INTO delivery_access_sessions(workspace_id, share_id, device_type, expires_at)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: AddClientAccessEvent :exec
INSERT INTO client_access_events(workspace_id, share_id, session_id, file_id, action, outcome, device_type, requested_bytes, correlation_id)
VALUES (sqlc.arg(workspace_id), sqlc.arg(share_id), sqlc.arg(session_id), NULLIF(sqlc.arg(file_id)::text, '')::uuid,
sqlc.arg(action), sqlc.arg(outcome), sqlc.arg(device_type), NULLIF(sqlc.arg(requested_bytes)::bigint, 0), sqlc.arg(correlation_id));
