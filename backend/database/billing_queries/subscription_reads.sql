-- name: HasOpenFixedSubscription :one
SELECT EXISTS(SELECT 1 FROM fixed_subscriptions
WHERE workspace_id = $1 AND status IN ('pending', 'active', 'past_due'))::boolean;

-- name: LatestFixedSubscriptionStatus :one
SELECT status FROM fixed_subscriptions WHERE workspace_id = $1
ORDER BY created_at DESC LIMIT 1;
