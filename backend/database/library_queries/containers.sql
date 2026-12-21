-- name: CreateLibraryContainer :one
INSERT INTO library_containers(workspace_id, kind, name, created_by)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListLibraryContainers :many
SELECT * FROM library_containers
WHERE workspace_id = $1 AND kind = $2
ORDER BY created_at DESC, id;

-- name: RenameLibraryContainer :one
UPDATE library_containers SET name = $3, updated_at = now()
WHERE workspace_id = $1 AND id = $2 AND kind = $4
RETURNING *;

-- name: DeleteLibraryContainer :execrows
DELETE FROM library_containers
WHERE workspace_id = $1 AND id = $2 AND kind = $3;
