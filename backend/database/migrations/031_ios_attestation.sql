CREATE TABLE ios_attestation_keys (
    key_id bytea PRIMARY KEY CHECK (octet_length(key_id) = 32),
    public_key bytea NOT NULL,
    counter bigint NOT NULL DEFAULT 0 CHECK (counter BETWEEN 0 AND 4294967295),
    receipt bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
