CREATE TABLE share_links (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users(id),
    token_hash bytea NOT NULL UNIQUE,
    password_hash text NOT NULL DEFAULT '',
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE share_link_files (
    share_id uuid NOT NULL REFERENCES share_links(id) ON DELETE CASCADE,
    media_file_id uuid NOT NULL REFERENCES media_files(id),
    PRIMARY KEY (share_id, media_file_id)
);

CREATE INDEX share_links_workspace_idx ON share_links(workspace_id, created_at DESC);
