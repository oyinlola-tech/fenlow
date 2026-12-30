-- name: ReadWorkspaceUploadLimits :one
SELECT monthly_max_files, monthly_max_bytes
FROM workspace_upload_limits WHERE workspace_id = $1;

-- name: SetWorkspaceUploadLimits :exec
INSERT INTO workspace_upload_limits(workspace_id, monthly_max_files, monthly_max_bytes)
VALUES ($1, $2, $3)
ON CONFLICT (workspace_id) DO UPDATE SET
    monthly_max_files = EXCLUDED.monthly_max_files,
    monthly_max_bytes = EXCLUDED.monthly_max_bytes,
    updated_at = now();

-- name: WorkspaceUploadLimitExceeded :one
SELECT COALESCE((
    SELECT (l.monthly_max_files IS NOT NULL AND count(r.id) >= l.monthly_max_files)
        OR (l.monthly_max_bytes IS NOT NULL AND COALESCE(sum(r.size_bytes), 0) + sqlc.arg(requested_bytes)::numeric > l.monthly_max_bytes)
    FROM workspace_upload_limits l
    LEFT JOIN storage_reservations r ON r.workspace_id = l.workspace_id
        AND r.created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
    WHERE l.workspace_id = sqlc.arg(workspace_id)
    GROUP BY l.monthly_max_files, l.monthly_max_bytes
), false)::boolean AS exceeded;
