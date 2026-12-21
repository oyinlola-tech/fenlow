-- name: AttachLibraryFile :execrows
INSERT INTO library_container_files(workspace_id, container_id, media_file_id, kind)
SELECT c.workspace_id, c.id, m.id, c.kind
FROM library_containers c JOIN media_files m ON m.workspace_id = c.workspace_id
WHERE c.workspace_id = sqlc.arg(workspace_id)::uuid
AND c.id = sqlc.arg(container_id)::uuid AND c.kind = sqlc.arg(kind)::text
AND m.id = sqlc.arg(file_id)::uuid
ON CONFLICT DO NOTHING;

-- name: DetachLibraryFile :execrows
DELETE FROM library_container_files
WHERE workspace_id = $1 AND container_id = $2 AND media_file_id = $3 AND kind = $4;

-- name: ListLibraryFiles :many
SELECT media_file_id FROM library_container_files
WHERE workspace_id = $1 AND container_id = $2 AND kind = $3
ORDER BY created_at DESC, media_file_id;
