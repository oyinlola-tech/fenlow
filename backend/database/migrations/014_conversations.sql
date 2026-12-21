CREATE TABLE conversations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('workspace', 'direct', 'group')),
    name text NOT NULL,
    next_sequence bigint NOT NULL DEFAULT 1 CHECK (next_sequence > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id)
);

CREATE TABLE conversation_members (
    conversation_id uuid NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (conversation_id, user_id)
);

INSERT INTO conversations(id, workspace_id, kind, name)
SELECT id, id, 'workspace', name FROM workspaces;

INSERT INTO conversation_members(conversation_id, user_id, role)
SELECT workspace_id, user_id, CASE WHEN role = 'owner' THEN 'owner' ELSE 'member' END
FROM workspace_members;

ALTER TABLE workspace_messages ADD COLUMN conversation_id uuid;
ALTER TABLE workspace_messages ADD COLUMN sequence bigint;
ALTER TABLE workspace_messages ADD COLUMN edited_at timestamptz;
ALTER TABLE workspace_messages ADD COLUMN deleted_at timestamptz;
ALTER TABLE workspace_messages ADD COLUMN reply_to uuid REFERENCES workspace_messages(id);
UPDATE workspace_messages SET conversation_id = workspace_id;
WITH ordered AS (
    SELECT id, row_number() OVER (PARTITION BY workspace_id ORDER BY created_at, id) AS seq
    FROM workspace_messages
)
UPDATE workspace_messages m SET sequence = ordered.seq FROM ordered WHERE m.id = ordered.id;
UPDATE conversations c SET next_sequence = COALESCE(
    (SELECT max(m.sequence) + 1 FROM workspace_messages m WHERE m.conversation_id = c.id), 1
);
ALTER TABLE workspace_messages ALTER COLUMN conversation_id SET NOT NULL;
ALTER TABLE workspace_messages ALTER COLUMN sequence SET NOT NULL;
ALTER TABLE workspace_messages ADD FOREIGN KEY (workspace_id, conversation_id)
REFERENCES conversations(workspace_id, id) ON DELETE CASCADE;
CREATE UNIQUE INDEX message_conversation_sequence ON workspace_messages(conversation_id, sequence);
CREATE INDEX conversation_members_user ON conversation_members(user_id, conversation_id);

CREATE TABLE message_outbox (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    conversation_id uuid NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    message_id uuid NOT NULL REFERENCES workspace_messages(id) ON DELETE CASCADE,
    event_type text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX message_outbox_pending ON message_outbox(created_at, id) WHERE published_at IS NULL;

CREATE FUNCTION sync_workspace_conversation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_TABLE_NAME = 'workspaces' THEN
        INSERT INTO conversations(id, workspace_id, kind, name) VALUES (NEW.id, NEW.id, 'workspace', NEW.name);
        RETURN NEW;
    END IF;
    IF TG_OP = 'DELETE' THEN
        DELETE FROM conversation_members cm USING conversations c
        WHERE cm.conversation_id = c.id AND c.workspace_id = OLD.workspace_id AND cm.user_id = OLD.user_id;
        RETURN OLD;
    END IF;
    INSERT INTO conversation_members(conversation_id, user_id, role)
    SELECT id, NEW.user_id, CASE WHEN NEW.role = 'owner' THEN 'owner' ELSE 'member' END
    FROM conversations WHERE workspace_id = NEW.workspace_id AND kind = 'workspace'
    ON CONFLICT (conversation_id, user_id) DO UPDATE SET role = EXCLUDED.role;
    RETURN NEW;
END;
$$;

CREATE TRIGGER workspace_conversation_create AFTER INSERT ON workspaces
FOR EACH ROW EXECUTE FUNCTION sync_workspace_conversation();
CREATE TRIGGER workspace_conversation_member AFTER INSERT OR UPDATE OR DELETE ON workspace_members
FOR EACH ROW EXECUTE FUNCTION sync_workspace_conversation();

CREATE TABLE conversation_cursors (
    conversation_id uuid NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delivered_sequence bigint NOT NULL DEFAULT 0 CHECK (delivered_sequence >= 0),
    read_sequence bigint NOT NULL DEFAULT 0 CHECK (read_sequence >= 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (conversation_id, user_id),
    CHECK (read_sequence <= delivered_sequence)
);

CREATE TABLE messaging_privacy (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    show_presence boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);
