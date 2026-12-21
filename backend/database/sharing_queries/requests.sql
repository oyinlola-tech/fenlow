-- name: CreateUploadRequest :exec
INSERT INTO upload_requests(id, workspace_id, created_by, token_hash, expires_at, max_files, max_bytes)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetActiveUploadRequest :one
SELECT * FROM upload_requests WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();

-- name: LinkRequestReservation :exec
INSERT INTO upload_request_reservations(request_id, reservation_id) VALUES ($1, $2);

-- name: GetRequestReservation :one
SELECT reservation_id FROM upload_request_reservations WHERE request_id = $1 AND reservation_id = $2;

-- name: RequestFileCount :one
SELECT count(*)::bigint FROM upload_request_reservations l
JOIN storage_reservations r ON r.id = l.reservation_id
WHERE l.request_id = $1 AND (r.status IN ('verifying', 'completed') OR (r.status = 'reserved' AND r.expires_at > now()));

-- name: RequestBytes :one
SELECT COALESCE(SUM(r.size_bytes), 0)::bigint FROM upload_request_reservations l
JOIN storage_reservations r ON r.id = l.reservation_id
WHERE l.request_id = $1 AND (r.status IN ('verifying', 'completed') OR (r.status = 'reserved' AND r.expires_at > now()));

-- name: RevokeUploadRequest :execrows
UPDATE upload_requests SET revoked_at = now() WHERE workspace_id = $1 AND id = $2 AND revoked_at IS NULL;

-- name: ListUploadRequests :many
SELECT * FROM upload_requests WHERE workspace_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY created_at DESC LIMIT 100;
