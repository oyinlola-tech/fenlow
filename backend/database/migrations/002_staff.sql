CREATE TABLE staff_permissions (
    name text PRIMARY KEY
);

INSERT INTO staff_permissions(name) VALUES
('users.read'), ('users.manage'), ('workspaces.read'), ('workspaces.manage'),
('support.read'), ('support.respond'), ('support.access_customer_view'),
('billing.read'), ('billing.manage'), ('storage.read'), ('storage.manage'),
('providers.read'), ('providers.manage'), ('admins.read'), ('admins.manage'),
('super_admins.create'), ('super_admins.manage'), ('audit.read'),
('settings.read'), ('settings.manage'), ('operations.read');

CREATE TABLE staff_accounts (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    role text NOT NULL CHECK (role IN ('super_admin','admin','support_agent','operations_agent','billing_administrator','auditor')),
    secret_ciphertext bytea NOT NULL,
    last_counter bigint NOT NULL DEFAULT -1,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE staff_account_permissions (
    user_id uuid NOT NULL REFERENCES staff_accounts(user_id),
    permission text NOT NULL REFERENCES staff_permissions(name),
    PRIMARY KEY (user_id, permission)
);

CREATE TABLE staff_sessions (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES staff_accounts(user_id),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE staff_invites (
    token_hash bytea PRIMARY KEY,
    email text NOT NULL REFERENCES users(email),
    role text NOT NULL CHECK (role IN ('super_admin','admin','support_agent','operations_agent','billing_administrator','auditor')),
    permissions text[] NOT NULL,
    secret_ciphertext bytea NOT NULL,
    invited_by uuid NOT NULL REFERENCES staff_accounts(user_id),
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz
);

CREATE TABLE staff_audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id uuid NOT NULL REFERENCES users(id),
    action text NOT NULL,
    target text NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE FUNCTION reject_staff_audit_changes() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'staff audit events are immutable';
END;
$$;

CREATE TRIGGER staff_audit_immutable
BEFORE UPDATE OR DELETE OR TRUNCATE ON staff_audit_events
FOR EACH STATEMENT EXECUTE FUNCTION reject_staff_audit_changes();
