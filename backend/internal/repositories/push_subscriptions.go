package repositories

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

func AllowedPushEndpoint(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, domain := range []string{"fcm.googleapis.com", "push.services.mozilla.com", "web.push.apple.com", "notify.windows.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func SavePushSubscription(ctx context.Context, store *Store, user uuid.UUID, sub webpush.Subscription) error {
	if !AllowedPushEndpoint(sub.Endpoint) || len(store.MessageKey) != 32 {
		return appErrors.ErrInvalid
	}
	auth, e1 := base64.RawURLEncoding.DecodeString(strings.TrimRight(sub.Keys.Auth, "="))
	key, e2 := base64.RawURLEncoding.DecodeString(strings.TrimRight(sub.Keys.P256dh, "="))
	if e1 != nil || e2 != nil || len(auth) != 16 || len(key) != 65 {
		return appErrors.ErrInvalid
	}
	raw, err := json.Marshal(sub)
	if err != nil {
		return err
	}
	sealed, err := lib.Seal(lib.CustomerAuthenticatorKey(store.MessageKey), raw)
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(sub.Endpoint))
	tag, err := store.Pool.Exec(ctx, `INSERT INTO push_subscriptions(user_id,endpoint_hash,subscription_ciphertext)
		VALUES ($1,$2,$3) ON CONFLICT(endpoint_hash) DO UPDATE SET subscription_ciphertext=EXCLUDED.subscription_ciphertext
		WHERE push_subscriptions.user_id=EXCLUDED.user_id`, user, hash[:], sealed)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return appErrors.ErrConflict
	}
	return nil
}

func DeletePushSubscription(ctx context.Context, store *Store, user uuid.UUID, endpoint string) error {
	hash := sha256.Sum256([]byte(endpoint))
	_, err := store.Pool.Exec(ctx, "DELETE FROM push_subscriptions WHERE user_id=$1 AND endpoint_hash=$2", user, hash[:])
	return err
}

func NotificationPreferences(ctx context.Context, store *Store, user uuid.UUID) (bool, bool, error) {
	var email, push bool
	err := store.Pool.QueryRow(ctx, `SELECT COALESCE((SELECT email_enabled FROM notification_preferences WHERE user_id=$1),true),
		COALESCE((SELECT push_enabled FROM notification_preferences WHERE user_id=$1),true)`, user).Scan(&email, &push)
	return email, push, err
}

func SetNotificationPreferences(ctx context.Context, store *Store, user uuid.UUID, email, push bool) error {
	_, err := store.Pool.Exec(ctx, `INSERT INTO notification_preferences(user_id,email_enabled,push_enabled) VALUES ($1,$2,$3)
		ON CONFLICT(user_id) DO UPDATE SET email_enabled=EXCLUDED.email_enabled,push_enabled=EXCLUDED.push_enabled`, user, email, push)
	return err
}
