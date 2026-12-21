-- name: CreatePaymentIntent :exec
INSERT INTO payment_intents(id, workspace_id, actor_id, purpose, amount_minor, currency, max_bytes, rate_minor_per_gb, monthly_cap_minor)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: SetCheckoutID :exec
UPDATE payment_intents SET provider_checkout_id = $2 WHERE id = $1 AND status = 'pending';

-- name: GetPaymentIntent :one
SELECT * FROM payment_intents WHERE id = $1;

-- name: AddPaymentEvent :execrows
INSERT INTO payment_events(provider_event_id, intent_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: MarkPaymentPaid :exec
UPDATE payment_intents SET status = 'paid' WHERE id = $1;

-- name: ActivateBillingAccount :exec
INSERT INTO billing_accounts(workspace_id, mode, currency, max_bytes, rate_minor_per_gb, monthly_cap_minor, paid_until)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (workspace_id) DO UPDATE SET mode = EXCLUDED.mode, currency = EXCLUDED.currency,
max_bytes = EXCLUDED.max_bytes, rate_minor_per_gb = EXCLUDED.rate_minor_per_gb,
monthly_cap_minor = EXCLUDED.monthly_cap_minor, paid_until = EXCLUDED.paid_until, updated_at = now();
