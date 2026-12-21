ALTER TABLE media_files ADD CONSTRAINT media_files_workspace_id_unique UNIQUE (workspace_id, id);

CREATE TABLE media_derivatives (
    workspace_id uuid NOT NULL,
    media_file_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('thumbnail', 'video_preview')),
    object_key text NOT NULL UNIQUE,
    content_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, media_file_id, kind),
    FOREIGN KEY (workspace_id, media_file_id) REFERENCES media_files(workspace_id, id) ON DELETE CASCADE
);

CREATE TABLE media_metadata (
    workspace_id uuid NOT NULL,
    media_file_id uuid NOT NULL,
    width integer NOT NULL CHECK (width > 0),
    height integer NOT NULL CHECK (height > 0),
    duration_ms bigint CHECK (duration_ms >= 0),
    PRIMARY KEY (workspace_id, media_file_id),
    FOREIGN KEY (workspace_id, media_file_id) REFERENCES media_files(workspace_id, id) ON DELETE CASCADE
);
