CREATE TABLE storage_reconciliation_checks (
    reservation_id uuid PRIMARY KEY REFERENCES storage_reservations(id) ON DELETE CASCADE,
    checked_at timestamptz NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('matched', 'missing', 'size_mismatch', 'unavailable')),
    observed_bytes bigint NOT NULL CHECK (observed_bytes >= -1)
);

CREATE INDEX storage_reconciliation_checked_at ON storage_reconciliation_checks(checked_at);
