CREATE TABLE native_push_registrations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    token_ciphertext bytea NOT NULL,
    platform text NOT NULL CHECK (platform IN ('android', 'ios')),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX native_push_registrations_user ON native_push_registrations(user_id);
