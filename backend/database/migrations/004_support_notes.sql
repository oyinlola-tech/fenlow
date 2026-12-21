CREATE TABLE staff_support_notes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    operator_id uuid NOT NULL REFERENCES staff_accounts(user_id),
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX staff_support_notes_workspace_idx ON staff_support_notes(workspace_id, created_at DESC);
