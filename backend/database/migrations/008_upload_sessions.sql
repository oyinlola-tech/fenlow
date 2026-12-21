ALTER TABLE storage_reservations DROP CONSTRAINT storage_reservations_status_check;
ALTER TABLE storage_reservations ADD CONSTRAINT storage_reservations_status_check
CHECK (status IN ('reserved', 'verifying', 'completed', 'aborted', 'expired', 'failed'));

ALTER TABLE storage_reservations ADD COLUMN cleaned_at timestamptz;

CREATE TABLE upload_sessions (
    reservation_id uuid PRIMARY KEY REFERENCES storage_reservations(id) ON DELETE CASCADE,
    provider_upload_id text NOT NULL CHECK (char_length(provider_upload_id) > 0),
    filename text NOT NULL CHECK (char_length(filename) BETWEEN 1 AND 255),
    content_type text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE media_files (
    id uuid PRIMARY KEY REFERENCES storage_reservations(id),
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    filename text NOT NULL,
    content_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX media_files_workspace_idx ON media_files(workspace_id, created_at DESC);
