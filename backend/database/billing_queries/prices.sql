-- name: LockBillingPrice :one
SELECT rate_minor_per_gb FROM billing_prices WHERE currency = $1 FOR SHARE;

-- name: SetBillingPrice :execrows
UPDATE billing_prices SET rate_minor_per_gb = sqlc.arg(rate)::bigint, updated_by = sqlc.arg(actor)::text::uuid, updated_at = now()
WHERE currency = sqlc.arg(currency);

-- name: ListBillingPrices :many
SELECT currency, rate_minor_per_gb FROM billing_prices ORDER BY currency;
