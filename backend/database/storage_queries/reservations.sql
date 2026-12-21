-- name: CreateStorageReservation :one
INSERT INTO storage_reservations(id, workspace_id, actor_id, provider, bucket, object_key, size_bytes, checksum, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: ExpireStorageReservations :exec
UPDATE storage_reservations SET status = 'expired'
WHERE workspace_id = $1 AND status = 'reserved' AND expires_at <= now();

-- name: ReservedStorageBytes :one
SELECT COALESCE(SUM(size_bytes), 0)::bigint FROM storage_reservations
WHERE workspace_id = $1 AND ((status = 'reserved' AND expires_at > now()) OR status = 'verifying');

-- name: CompletedStorageBytes :one
SELECT COALESCE(SUM(size_bytes), 0)::bigint FROM storage_reservations
WHERE workspace_id = $1 AND status = 'completed';

-- name: GetStorageReservation :one
SELECT * FROM storage_reservations WHERE workspace_id = $1 AND id = $2;

-- name: AbortStorageReservation :execrows
UPDATE storage_reservations SET status = 'aborted'
WHERE workspace_id = $1 AND id = $2 AND status = 'reserved' AND expires_at > now();

-- name: ListStorageCleanupCandidates :many
SELECT * FROM storage_reservations
WHERE cleaned_at IS NULL AND (
    status IN ('aborted', 'expired', 'failed') OR
    (status = 'reserved' AND expires_at <= now())
)
ORDER BY expires_at LIMIT 100;

-- name: MarkStorageCleaned :exec
UPDATE storage_reservations
SET cleaned_at = now(), status = CASE WHEN status = 'reserved' THEN 'expired' ELSE status END
WHERE workspace_id = $1 AND id = $2 AND status IN ('reserved', 'aborted', 'expired', 'failed');
