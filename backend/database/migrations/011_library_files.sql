CREATE TABLE library_container_files (
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    container_id uuid NOT NULL REFERENCES library_containers(id) ON DELETE CASCADE,
    media_file_id uuid NOT NULL REFERENCES media_files(id),
    kind text NOT NULL CHECK (kind IN ('folder', 'collection')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (container_id, media_file_id)
);

CREATE UNIQUE INDEX library_file_one_folder_idx
ON library_container_files(workspace_id, media_file_id) WHERE kind = 'folder';
