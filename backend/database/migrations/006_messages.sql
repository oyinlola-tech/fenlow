CREATE TABLE workspace_messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    sender_id uuid NOT NULL REFERENCES users(id),
    client_id uuid NOT NULL,
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 4000),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, sender_id, client_id)
);

CREATE INDEX workspace_messages_time_idx
ON workspace_messages(workspace_id, created_at DESC, id DESC);
