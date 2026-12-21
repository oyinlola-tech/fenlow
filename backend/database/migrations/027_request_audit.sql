CREATE TABLE request_audit (
    id uuid PRIMARY KEY,
    source text CHECK (source IN ('web','mobile','desktop','admin_desktop','public_client','internal_service')),
    method text NOT NULL,
    route text NOT NULL DEFAULT '',
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    workspace_id uuid,
    app_version text NOT NULL DEFAULT '',
    platform text NOT NULL DEFAULT '',
    installation_hash text NOT NULL DEFAULT '',
    ip_hash text NOT NULL DEFAULT '',
    origin text NOT NULL DEFAULT '',
    hostname text NOT NULL DEFAULT '',
    started_at timestamptz NOT NULL,
    status integer,
    duration_ms bigint,
    decision text NOT NULL DEFAULT '',
    challenge_action text NOT NULL DEFAULT '',
    challenge_outcome text NOT NULL DEFAULT '',
    auth_outcome text NOT NULL DEFAULT ''
);
CREATE INDEX request_audit_recent ON request_audit(started_at DESC);
CREATE INDEX request_audit_actor ON request_audit(actor_id, started_at DESC);
CREATE INDEX request_audit_source ON request_audit(source, started_at DESC);
INSERT INTO staff_permissions(name) VALUES ('security.requests.read'), ('security.requests.identifiers') ON CONFLICT DO NOTHING;
