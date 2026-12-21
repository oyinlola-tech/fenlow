CREATE TABLE billing_accounts (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces(id),
    mode text NOT NULL CHECK (mode IN ('fixed', 'payg')),
    currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
    max_bytes bigint NOT NULL CHECK (max_bytes > 0),
    rate_minor_per_gb bigint NOT NULL CHECK (rate_minor_per_gb >= 0),
    monthly_cap_minor bigint NOT NULL CHECK (monthly_cap_minor > 0),
    paid_until timestamptz NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE billing_periods (
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    period_start timestamptz NOT NULL,
    peak_bytes bigint NOT NULL DEFAULT 0 CHECK (peak_bytes >= 0),
    charged_minor bigint NOT NULL DEFAULT 0 CHECK (charged_minor >= 0),
    currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
    PRIMARY KEY (workspace_id, period_start)
);

CREATE TABLE wallet_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
    delta_minor bigint NOT NULL CHECK (delta_minor <> 0),
    reference text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE FUNCTION reject_wallet_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'wallet entries are immutable';
END;
$$;

CREATE TRIGGER wallet_entries_immutable
BEFORE UPDATE OR DELETE OR TRUNCATE ON wallet_entries
FOR EACH STATEMENT EXECUTE FUNCTION reject_wallet_mutation();

CREATE TABLE payment_intents (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    actor_id uuid NOT NULL REFERENCES users(id),
    purpose text NOT NULL CHECK (purpose IN ('topup', 'fixed')),
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
    max_bytes bigint NOT NULL CHECK (max_bytes > 0),
    rate_minor_per_gb bigint NOT NULL CHECK (rate_minor_per_gb >= 0),
    monthly_cap_minor bigint NOT NULL CHECK (monthly_cap_minor > 0),
    provider_checkout_id text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE payment_events (
    provider_event_id text PRIMARY KEY,
    intent_id uuid NOT NULL REFERENCES payment_intents(id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE billing_invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces(id),
    period_start timestamptz NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL CHECK (currency IN ('NGN', 'USD')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, period_start)
);
