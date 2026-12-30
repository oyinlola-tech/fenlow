ALTER TABLE request_audit
    ADD COLUMN challenge_reason text NOT NULL DEFAULT '',
    ADD COLUMN hostname_validation text NOT NULL DEFAULT '',
    ADD COLUMN rate_limit text NOT NULL DEFAULT '';
