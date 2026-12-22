CREATE TABLE messaging_devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential bytea NOT NULL,
    credential_hash bytea NOT NULL,
    approved_at timestamptz,
    approved_by uuid REFERENCES messaging_devices(id),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, credential_hash),
    CHECK ((approved_at IS NULL) = (approved_by IS NULL))
);
CREATE INDEX messaging_devices_user ON messaging_devices(user_id);

CREATE TABLE messaging_key_packages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id uuid NOT NULL REFERENCES messaging_devices(id) ON DELETE CASCADE,
    package_hash bytea NOT NULL UNIQUE,
    package bytea NOT NULL,
    consumed_at timestamptz,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX messaging_key_packages_available ON messaging_key_packages(device_id, expires_at)
    WHERE consumed_at IS NULL;

CREATE TABLE messaging_encryption_groups (
    conversation_id uuid PRIMARY KEY REFERENCES conversations(id) ON DELETE CASCADE,
    group_id bytea NOT NULL UNIQUE,
    epoch bigint NOT NULL CHECK (epoch >= 0),
    membership_pending boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE messaging_encrypted_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid NOT NULL REFERENCES messaging_encryption_groups(conversation_id) ON DELETE CASCADE,
    device_id uuid NOT NULL REFERENCES messaging_devices(id),
    client_id uuid NOT NULL,
    epoch bigint NOT NULL CHECK (epoch >= 0),
    sequence bigint NOT NULL CHECK (sequence > 0),
    kind text NOT NULL CHECK (kind IN ('application','proposal','commit','welcome')),
    payload bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (conversation_id, sequence),
    UNIQUE (conversation_id, device_id, client_id)
);

CREATE TABLE messaging_event_recipients (
    event_id uuid NOT NULL REFERENCES messaging_encrypted_events(id) ON DELETE CASCADE,
    device_id uuid NOT NULL REFERENCES messaging_devices(id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, device_id)
);
