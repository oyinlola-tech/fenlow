CREATE TABLE workspace_activity_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    actor_id uuid REFERENCES users(id),
    actor_type text NOT NULL,
    action text NOT NULL,
    target_type text NOT NULL,
    target_id uuid NOT NULL,
    source text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('success', 'failure', 'partial')),
    correlation_id text NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(metadata) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX workspace_activity_page ON workspace_activity_events(workspace_id, created_at DESC, id DESC);
CREATE INDEX workspace_activity_target ON workspace_activity_events(workspace_id, target_type, target_id, created_at DESC);

INSERT INTO workspace_activity_events(id, workspace_id, actor_id, actor_type, action, target_type, target_id, source, outcome, correlation_id, created_at)
SELECT id, workspace_id, actor_id, 'member', action, 'workspace', workspace_id, 'legacy', 'success', id::text, created_at FROM audit_logs;

CREATE FUNCTION project_workspace_audit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO workspace_activity_events(id, workspace_id, actor_id, actor_type, action, target_type, target_id, source, outcome, correlation_id, created_at)
    VALUES (NEW.id, NEW.workspace_id, NEW.actor_id,
        COALESCE((SELECT role FROM workspace_members WHERE workspace_id = NEW.workspace_id AND user_id = NEW.actor_id), 'member'),
        NEW.action, 'workspace', NEW.workspace_id, 'api', 'success', NEW.id::text, NEW.created_at);
    RETURN NEW;
END;
$$;

CREATE TRIGGER workspace_audit_projection AFTER INSERT ON audit_logs
FOR EACH ROW EXECUTE FUNCTION project_workspace_audit();

CREATE TABLE delivery_access_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    share_id uuid NOT NULL REFERENCES share_links(id),
    device_type text NOT NULL,
    verified_email boolean NOT NULL DEFAULT false,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX delivery_sessions_share ON delivery_access_sessions(share_id, created_at DESC);

CREATE TABLE client_access_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    share_id uuid NOT NULL REFERENCES share_links(id),
    session_id uuid NOT NULL REFERENCES delivery_access_sessions(id),
    file_id uuid REFERENCES media_files(id),
    action text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('success', 'failure', 'partial')),
    device_type text NOT NULL,
    requested_bytes bigint CHECK (requested_bytes >= 0),
    transferred_bytes bigint CHECK (transferred_bytes >= 0),
    correlation_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX client_access_page ON client_access_events(workspace_id, created_at DESC, id DESC);
CREATE INDEX client_access_share ON client_access_events(workspace_id, share_id, created_at DESC);
CREATE INDEX client_access_file ON client_access_events(workspace_id, file_id, created_at DESC);

CREATE FUNCTION reject_activity_changes() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'activity events are append only';
END;
$$;

CREATE TRIGGER workspace_activity_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON workspace_activity_events
FOR EACH STATEMENT EXECUTE FUNCTION reject_activity_changes();
CREATE TRIGGER client_access_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON client_access_events
FOR EACH STATEMENT EXECUTE FUNCTION reject_activity_changes();
