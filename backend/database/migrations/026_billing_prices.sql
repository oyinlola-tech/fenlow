CREATE TABLE billing_prices (
    currency text PRIMARY KEY CHECK (currency IN ('USD', 'NGN')),
    rate_minor_per_gb bigint CHECK (rate_minor_per_gb > 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES users(id)
);

INSERT INTO billing_prices(currency, rate_minor_per_gb) VALUES ('USD', 100), ('NGN', NULL);

ALTER TABLE sessions ADD COLUMN sensitive_verified_at timestamptz;

CREATE TABLE workspace_billing_countries (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces(id),
    country text NOT NULL CHECK (country ~ '^[A-Z]{2}$'),
    currency text NOT NULL CHECK (currency IN ('USD', 'NGN')),
    created_at timestamptz NOT NULL DEFAULT now()
);
