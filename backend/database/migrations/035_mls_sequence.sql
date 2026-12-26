ALTER TABLE messaging_encryption_groups ADD COLUMN next_sequence bigint NOT NULL DEFAULT 1 CHECK (next_sequence > 0);
