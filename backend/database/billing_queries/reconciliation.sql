-- name: ListDuePaymentChecks :many
SELECT id, provider_checkout_id, check_attempts FROM payment_intents
WHERE status = 'pending' AND provider_checkout_id <> '' AND next_check_at <= now()
ORDER BY next_check_at, id LIMIT 100;

-- name: SchedulePaymentCheck :exec
UPDATE payment_intents SET next_check_at = now() + (sqlc.arg(delay_seconds)::bigint * interval '1 second'), check_attempts = LEAST(check_attempts + 1, 1000000)
WHERE id = $1 AND status = 'pending';

-- name: StopPaymentCheck :exec
UPDATE payment_intents SET next_check_at = NULL
WHERE id = $1 AND status = 'pending';
