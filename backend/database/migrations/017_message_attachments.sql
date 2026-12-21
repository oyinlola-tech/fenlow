CREATE TABLE message_attachments (
    message_id uuid NOT NULL REFERENCES workspace_messages(id) ON DELETE CASCADE,
    media_id uuid NOT NULL REFERENCES media_files(id),
    position integer NOT NULL CHECK (position >= 0 AND position < 10),
    PRIMARY KEY (message_id, media_id),
    UNIQUE (message_id, position)
);
