CREATE TABLE staff_support_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    operator_id uuid NOT NULL REFERENCES staff_accounts(user_id),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    reason text NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX staff_support_operator_idx ON staff_support_sessions(operator_id, expires_at);
