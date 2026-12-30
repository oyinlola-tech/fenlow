CREATE TABLE workspace_upload_limits (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE,
    monthly_max_files bigint CHECK (monthly_max_files > 0),
    monthly_max_bytes bigint CHECK (monthly_max_bytes > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX storage_reservations_month_idx
ON storage_reservations(workspace_id, created_at);
