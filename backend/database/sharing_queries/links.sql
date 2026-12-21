-- name: CreateShareLink :exec
INSERT INTO share_links(id, workspace_id, created_by, token_hash, password_hash, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: AddShareFile :execrows
INSERT INTO share_link_files(share_id, media_file_id)
SELECT sqlc.arg(share_id)::uuid, id FROM media_files WHERE workspace_id = sqlc.arg(workspace_id)::uuid AND id = sqlc.arg(file_id)::uuid;

-- name: GetActiveShare :one
SELECT * FROM share_links WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();

-- name: ListShareFileIDs :many
SELECT media_file_id FROM share_link_files WHERE share_id = $1 ORDER BY media_file_id;

-- name: RevokeShareLink :execrows
UPDATE share_links SET revoked_at = now() WHERE workspace_id = $1 AND id = $2 AND revoked_at IS NULL;

-- name: ListShareLinks :many
SELECT * FROM share_links WHERE workspace_id = $1 AND revoked_at IS NULL AND expires_at > now() ORDER BY created_at DESC LIMIT 100;
