-- name: CreateMediaArchive :exec
INSERT INTO media_archives (id, workspace_id, created_by, provider, bucket, object_key, status, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, 'queued', $7);

-- name: AddArchiveFile :exec
INSERT INTO media_archive_files (archive_id, media_file_id) VALUES ($1, $2);

-- name: GetMediaArchive :one
SELECT * FROM media_archives WHERE workspace_id = $1 AND id = $2;

-- name: ListArchiveFiles :many
SELECT media_file_id FROM media_archive_files WHERE archive_id = $1 ORDER BY media_file_id;

-- name: MarkArchiveReady :exec
UPDATE media_archives SET status = 'ready', size_bytes = $3 WHERE workspace_id = $1 AND id = $2 AND status = 'queued' AND expires_at > now();

-- name: ListExpiredArchives :many
SELECT * FROM media_archives WHERE expires_at <= now() AND status <> 'expired' ORDER BY expires_at LIMIT 50;

-- name: MarkArchiveExpired :exec
UPDATE media_archives SET status = 'expired' WHERE workspace_id = $1 AND id = $2;

-- name: CountActiveArchives :one
SELECT count(*) FROM media_archives WHERE workspace_id = $1 AND expires_at > now() AND status IN ('queued', 'ready');

-- name: MarkArchiveFailed :exec
UPDATE media_archives SET status = 'failed' WHERE workspace_id = $1 AND id = $2 AND status = 'queued';
