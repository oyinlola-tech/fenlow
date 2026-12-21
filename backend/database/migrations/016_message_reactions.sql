CREATE TABLE message_reactions (
    message_id uuid NOT NULL REFERENCES workspace_messages(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reaction text NOT NULL CHECK (reaction IN ('like', 'love', 'laugh', 'celebrate')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (message_id, user_id, reaction)
);
