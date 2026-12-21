CREATE INDEX users_signup_alias_idx ON users (
    (lower(split_part(split_part(email, '@', 1), '+', 1))),
    (lower(split_part(email, '@', 2)))
);
CREATE TABLE signup_risk_signals (
    user_id uuid NOT NULL REFERENCES users(id),
    related_user_id uuid NOT NULL REFERENCES users(id),
    signal text NOT NULL CHECK (signal IN ('similar_address')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, related_user_id, signal),
    CHECK (user_id <> related_user_id)
);
CREATE TABLE signup_eligibility_reviews (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    excluded boolean NOT NULL,
    reviewed_by uuid NOT NULL REFERENCES staff_accounts(user_id),
    reason text NOT NULL,
    reviewed_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE signup_review_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id),
    actor_id uuid NOT NULL REFERENCES staff_accounts(user_id),
    excluded boolean NOT NULL,
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER immutable_signup_review_events
BEFORE UPDATE OR DELETE OR TRUNCATE ON signup_review_events
FOR EACH STATEMENT EXECUTE FUNCTION reject_trial_event_mutation();
CREATE TABLE trial_eligibility_snapshots (
    campaign_id uuid NOT NULL REFERENCES trial_campaigns(id),
    user_id uuid NOT NULL REFERENCES users(id),
    outcome text NOT NULL,
    reason text NOT NULL,
    evaluated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (campaign_id, user_id)
);
CREATE TRIGGER immutable_trial_eligibility_snapshots
BEFORE UPDATE OR DELETE OR TRUNCATE ON trial_eligibility_snapshots
FOR EACH STATEMENT EXECUTE FUNCTION reject_trial_event_mutation();
