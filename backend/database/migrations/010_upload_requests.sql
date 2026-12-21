CREATE TABLE upload_requests (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users(id),
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    max_files integer NOT NULL CHECK (max_files BETWEEN 1 AND 50),
    max_bytes bigint NOT NULL CHECK (max_bytes > 0),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE upload_request_reservations (
    request_id uuid NOT NULL REFERENCES upload_requests(id),
    reservation_id uuid PRIMARY KEY REFERENCES storage_reservations(id)
);

CREATE INDEX upload_requests_workspace_idx ON upload_requests(workspace_id, created_at DESC);
CREATE INDEX upload_request_reservations_request_idx ON upload_request_reservations(request_id);
