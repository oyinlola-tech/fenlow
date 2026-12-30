CREATE TABLE storage_warning_push_deliveries (
    workspace_id uuid NOT NULL,
    period_start timestamptz NOT NULL,
    threshold_percent integer NOT NULL,
    channel text NOT NULL CHECK (channel IN ('push', 'native_push')),
    destination_id uuid NOT NULL,
    delivered boolean NOT NULL DEFAULT false,
    retry_after timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, period_start, threshold_percent, channel, destination_id),
    FOREIGN KEY (workspace_id, period_start, threshold_percent)
        REFERENCES storage_usage_warnings(workspace_id, period_start, threshold_percent) ON DELETE CASCADE
);
