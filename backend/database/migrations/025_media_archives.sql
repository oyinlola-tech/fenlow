CREATE TABLE media_archives (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users(id),
    provider text NOT NULL CHECK (provider IN ('r2', 'b2')),
    bucket text NOT NULL,
    object_key text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'ready', 'failed', 'expired')),
    size_bytes bigint NOT NULL DEFAULT 0 CHECK (size_bytes >= 0),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE media_archive_files (
    archive_id uuid NOT NULL REFERENCES media_archives(id) ON DELETE CASCADE,
    media_file_id uuid NOT NULL REFERENCES media_files(id),
    PRIMARY KEY (archive_id, media_file_id)
);

CREATE INDEX media_archives_expiry_idx ON media_archives(expires_at) WHERE status <> 'expired';
