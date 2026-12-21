CREATE TABLE library_containers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('folder', 'collection')),
    name text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 120),
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX library_container_name_idx
ON library_containers(workspace_id, kind, lower(name));

CREATE INDEX library_container_workspace_idx
ON library_containers(workspace_id, kind, created_at DESC);
