CREATE TABLE storage_usage_warnings (
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    period_start timestamptz NOT NULL,
    threshold_percent integer NOT NULL CHECK (threshold_percent BETWEEN 1 AND 100),
    used_bytes bigint NOT NULL CHECK (used_bytes >= 0),
    limit_bytes bigint NOT NULL CHECK (limit_bytes > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, period_start, threshold_percent)
);
