-- name: CreateUploadSession :exec
INSERT INTO upload_sessions(reservation_id, provider_upload_id, filename, content_type)
VALUES ($1, $2, $3, $4);

-- name: GetUploadSession :one
SELECT * FROM upload_sessions WHERE reservation_id = $1;

-- name: MarkStorageVerifying :execrows
UPDATE storage_reservations SET status = 'verifying'
WHERE workspace_id = $1 AND id = $2 AND status = 'reserved' AND expires_at > now();

-- name: MarkStorageCompleted :execrows
UPDATE storage_reservations SET status = 'completed'
WHERE workspace_id = $1 AND id = $2 AND status = 'verifying';

-- name: MarkStorageFailed :execrows
UPDATE storage_reservations SET status = 'failed'
WHERE workspace_id = $1 AND id = $2 AND status = 'verifying';

-- name: CreateMediaFile :exec
INSERT INTO media_files(id, workspace_id, filename, content_type, created_by, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListMediaFiles :many
SELECT * FROM media_files WHERE workspace_id = $1 ORDER BY created_at DESC, id DESC LIMIT 100;

-- name: GetMediaFile :one
SELECT * FROM media_files WHERE workspace_id = $1 AND id = $2;
