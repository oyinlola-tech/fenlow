CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    email_enabled boolean NOT NULL DEFAULT true,
    push_enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE push_subscriptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint_hash bytea NOT NULL UNIQUE,
    subscription_ciphertext bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);
CREATE TABLE notification_deliveries (
    notification_id uuid NOT NULL REFERENCES message_notifications(id) ON DELETE CASCADE,
    channel text NOT NULL CHECK (channel IN ('email','push')),
    destination_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (notification_id, channel, destination_id)
);
CREATE INDEX message_notifications_unread_age ON message_notifications(created_at) WHERE read_at IS NULL;
ALTER TABLE notification_deliveries ADD COLUMN delivered boolean NOT NULL DEFAULT true;
ALTER TABLE notification_deliveries ADD COLUMN retry_after timestamptz;
