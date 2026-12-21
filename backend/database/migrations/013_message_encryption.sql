ALTER TABLE workspace_messages ADD COLUMN encrypted boolean NOT NULL DEFAULT false;
ALTER TABLE workspace_messages DROP CONSTRAINT workspace_messages_body_check;
ALTER TABLE workspace_messages ADD CONSTRAINT workspace_messages_body_check CHECK (char_length(body) BETWEEN 1 AND 24000);
