ALTER TABLE users ADD COLUMN signup_security_passed boolean NOT NULL DEFAULT false;
CREATE TABLE signup_challenge_redemptions (
    token_hash bytea PRIMARY KEY,
    expires_at timestamptz NOT NULL
);
CREATE TABLE signup_security_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    outcome text NOT NULL,
    user_id uuid REFERENCES users(id),
    correlation_id text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE trial_campaigns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    starts_at timestamptz NOT NULL,
    closes_at timestamptz NOT NULL CHECK (closes_at > starts_at),
    max_winners integer NOT NULL CHECK (max_winners BETWEEN 1 AND 5),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
    selected_at timestamptz,
    candidate_count integer,
    algorithm_version text,
    execution_source text
);
CREATE TABLE trial_candidates (
    campaign_id uuid NOT NULL REFERENCES trial_campaigns(id),
    user_id uuid NOT NULL REFERENCES users(id),
    rank integer NOT NULL,
    eligibility text NOT NULL,
    evaluated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (campaign_id, user_id),
    UNIQUE (campaign_id, rank)
);
CREATE TABLE trial_awards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES trial_campaigns(id),
    user_id uuid NOT NULL UNIQUE REFERENCES users(id),
    slot integer NOT NULL CHECK (slot BETWEEN 1 AND 5),
    status text NOT NULL CHECK (status IN ('selected','active','disqualified')),
    selected_at timestamptz NOT NULL DEFAULT now(),
    starts_at timestamptz,
    expires_at timestamptz,
    workspace_id uuid UNIQUE REFERENCES workspaces(id)
);
CREATE UNIQUE INDEX trial_active_slot ON trial_awards(campaign_id, slot) WHERE status <> 'disqualified';
CREATE TABLE trial_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES trial_campaigns(id),
    user_id uuid REFERENCES users(id),
    actor_id uuid REFERENCES users(id),
    outcome text NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE FUNCTION reject_trial_event_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'trial events are immutable';
END;
$$;
CREATE TRIGGER immutable_trial_events BEFORE UPDATE OR DELETE OR TRUNCATE ON trial_events
FOR EACH STATEMENT EXECUTE FUNCTION reject_trial_event_mutation();
CREATE INDEX trial_campaign_due ON trial_campaigns(closes_at) WHERE status = 'open';
INSERT INTO staff_permissions(name) VALUES ('trials.read'), ('trials.manage');
CREATE TABLE password_reset_tokens (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX password_reset_user ON password_reset_tokens(user_id);
CREATE INDEX signup_redemptions_expiry ON signup_challenge_redemptions(expires_at);
CREATE INDEX password_reset_expiry ON password_reset_tokens(expires_at);
