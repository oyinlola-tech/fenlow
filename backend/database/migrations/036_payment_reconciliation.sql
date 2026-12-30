ALTER TABLE payment_intents ADD COLUMN next_check_at timestamptz DEFAULT now();
ALTER TABLE payment_intents ADD COLUMN check_attempts integer NOT NULL DEFAULT 0 CHECK (check_attempts >= 0);
CREATE INDEX payment_intents_reconciliation ON payment_intents(next_check_at)
WHERE status = 'pending' AND provider_checkout_id <> '' AND next_check_at IS NOT NULL;
