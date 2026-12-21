-- name: GetMediaDerivative :one
SELECT * FROM media_derivatives
WHERE workspace_id = $1 AND media_file_id = $2 AND kind = $3;

-- name: UpsertMediaDerivative :exec
INSERT INTO media_derivatives (workspace_id, media_file_id, kind, object_key, content_type, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id, media_file_id, kind) DO UPDATE SET
    object_key = EXCLUDED.object_key, content_type = EXCLUDED.content_type, size_bytes = EXCLUDED.size_bytes;

-- name: UpsertMediaMetadata :exec
INSERT INTO media_metadata (workspace_id, media_file_id, width, height, duration_ms)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (workspace_id, media_file_id) DO UPDATE SET
    width = EXCLUDED.width, height = EXCLUDED.height, duration_ms = EXCLUDED.duration_ms;
