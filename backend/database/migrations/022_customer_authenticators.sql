CREATE TABLE customer_totp (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    secret_ciphertext bytea NOT NULL,
    confirmed boolean NOT NULL DEFAULT false,
    last_counter bigint NOT NULL DEFAULT -1,
    enrollment_expires_at timestamptz NOT NULL
);
CREATE TABLE customer_passkeys (
    credential_id bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential jsonb NOT NULL,
    flags integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX customer_passkeys_user ON customer_passkeys(user_id);
CREATE TABLE customer_webauthn_challenges (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose text NOT NULL CHECK (purpose IN ('register','login','delete','stepup')),
    session_data jsonb NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX customer_webauthn_expiry ON customer_webauthn_challenges(expires_at);
CREATE TABLE customer_security_proofs (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
ALTER TABLE verification_tokens ADD COLUMN code_hash bytea;
ALTER TABLE verification_tokens ADD COLUMN code_attempts integer NOT NULL DEFAULT 0;
CREATE TABLE trusted_customer_devices (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX trusted_customer_devices_user ON trusted_customer_devices(user_id);
