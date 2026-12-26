CREATE TABLE fixed_subscriptions (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    actor_id uuid NOT NULL REFERENCES users(id),
    product_id text NOT NULL,
    currency text NOT NULL CHECK (currency = 'USD'),
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    max_bytes bigint NOT NULL CHECK (max_bytes > 0),
    rate_minor_per_gb bigint NOT NULL CHECK (rate_minor_per_gb > 0),
    status text NOT NULL CHECK (status IN ('pending', 'active', 'past_due', 'canceled', 'unpaid', 'abandoned')),
    provider_checkout_id text NOT NULL DEFAULT '',
    provider_subscription_id text UNIQUE,
    provider_customer_id text,
    last_event_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX fixed_subscriptions_open_workspace ON fixed_subscriptions(workspace_id)
WHERE status IN ('pending', 'active', 'past_due');
