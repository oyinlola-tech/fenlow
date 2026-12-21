CREATE TABLE storage_reservations (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    actor_id uuid NOT NULL REFERENCES users(id),
    provider text NOT NULL CHECK (provider IN ('r2', 'b2')),
    bucket text NOT NULL CHECK (char_length(bucket) > 0),
    object_key text NOT NULL UNIQUE,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    checksum text NOT NULL CHECK (checksum ~ '^[a-f0-9]{64}$'),
    status text NOT NULL DEFAULT 'reserved' CHECK (status IN ('reserved', 'completed', 'aborted', 'expired')),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX storage_reservations_workspace_idx
ON storage_reservations(workspace_id, status, expires_at);
