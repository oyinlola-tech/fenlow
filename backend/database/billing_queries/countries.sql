-- name: EnsureWorkspaceBillingCountry :exec
INSERT INTO workspace_billing_countries(workspace_id, country, currency)
VALUES ($1, $2, $3) ON CONFLICT (workspace_id) DO NOTHING;

-- name: GetWorkspaceBillingCountry :one
SELECT country, currency FROM workspace_billing_countries WHERE workspace_id = $1;
