-- name: ListStorageReconciliationCandidates :many
SELECT r.id, r.workspace_id, r.provider, r.bucket, r.object_key, r.size_bytes
FROM storage_reservations r
LEFT JOIN storage_reconciliation_checks c ON c.reservation_id = r.id
WHERE r.status = 'completed'
AND (c.reservation_id IS NULL
    OR (c.outcome = 'unavailable' AND c.checked_at < sqlc.arg(retry_before)::timestamptz)
    OR (c.outcome <> 'unavailable' AND c.checked_at < sqlc.arg(recheck_before)::timestamptz))
ORDER BY c.checked_at ASC NULLS FIRST, r.id
LIMIT 50;

-- name: RecordStorageReconciliation :exec
INSERT INTO storage_reconciliation_checks(reservation_id, checked_at, outcome, observed_bytes)
VALUES ($1, $2, $3, $4)
ON CONFLICT (reservation_id) DO UPDATE
SET checked_at = EXCLUDED.checked_at, outcome = EXCLUDED.outcome, observed_bytes = EXCLUDED.observed_bytes
WHERE storage_reconciliation_checks.checked_at < EXCLUDED.checked_at;
