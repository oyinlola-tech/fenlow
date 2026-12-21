-- name: GetBillingAccount :one
SELECT * FROM billing_accounts WHERE workspace_id = $1;

-- name: GetBillingPeriod :one
SELECT * FROM billing_periods WHERE workspace_id = $1 AND period_start = $2;

-- name: EnsureBillingPeriod :exec
INSERT INTO billing_periods(workspace_id, period_start, currency) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: UpdateBillingPeriod :exec
UPDATE billing_periods SET peak_bytes = $3, charged_minor = $4
WHERE workspace_id = $1 AND period_start = $2;

-- name: WalletBalance :one
SELECT COALESCE(SUM(delta_minor), 0)::bigint FROM wallet_entries
WHERE workspace_id = $1 AND currency = $2;

-- name: AddWalletEntry :exec
INSERT INTO wallet_entries(workspace_id, currency, delta_minor, reference)
VALUES ($1, $2, $3, $4);

-- name: ListBillingPeriodsToInvoice :many
SELECT p.* FROM billing_periods p LEFT JOIN billing_invoices i
ON i.workspace_id = p.workspace_id AND i.period_start = p.period_start
WHERE p.period_start < date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
AND i.id IS NULL ORDER BY p.period_start LIMIT 100;

-- name: CreateBillingInvoice :exec
INSERT INTO billing_invoices(workspace_id, period_start, amount_minor, currency)
VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;

-- name: ListBillingInvoices :many
SELECT * FROM billing_invoices WHERE workspace_id = $1 ORDER BY period_start DESC LIMIT 100;

-- name: ListPaygAccountsAfter :many
SELECT workspace_id FROM billing_accounts
WHERE mode = 'payg' AND workspace_id > $1 ORDER BY workspace_id LIMIT 100;
