package workers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

const unreadPushMessage = "You have an unread workspace message."

func RunNotificationDelivery(ctx context.Context, store *repositories.Store, queue *jobs.EmailQueue, config configs.NotificationConfig, native *NativePush, webURL string) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		for _, channel := range []string{"email", "push", "native_push"} {
			if channel == "push" && config.PrivateKey == "" {
				continue
			}
			if channel == "native_push" && native == nil {
				continue
			}
			for count := 0; count < 100; count++ {
				found, err := deliverNotification(ctx, store, queue, config, native, webURL, channel)
				if err != nil {
					if ctx.Err() == nil {
						slog.Error("notification delivery failed", "channel", channel)
					}
					break
				}
				if !found {
					break
				}
			}
		}
		for count := 0; count < 100; count++ {
			found, err := DeliverUsageWarning(ctx, store, queue, webURL)
			if err != nil {
				if ctx.Err() == nil {
					slog.Error("storage warning email enqueue failed")
				}
				break
			}
			if !found {
				break
			}
		}
		for _, channel := range []string{"push", "native_push"} {
			if channel == "push" && config.PrivateKey == "" || channel == "native_push" && native == nil {
				continue
			}
			for count := 0; count < 100; count++ {
				found, err := DeliverUsageWarningPush(ctx, store, config, native, channel)
				if err != nil {
					if ctx.Err() == nil {
						slog.Error("storage warning push failed", "channel", channel)
					}
					break
				}
				if !found {
					break
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func deliverNotification(ctx context.Context, store *repositories.Store, queue *jobs.EmailQueue, config configs.NotificationConfig, native *NativePush, webURL, channel string) (bool, error) {
	found := false
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var notification, destination uuid.UUID
		var email string
		var ciphertext []byte
		var err error
		switch channel {
		case "email":
			err = tx.QueryRow(ctx, `SELECT n.id,n.user_id,u.email FROM message_notifications n
				JOIN users u ON u.id=n.user_id AND u.verified_at IS NOT NULL
				JOIN conversation_members cm ON cm.conversation_id=n.conversation_id AND cm.user_id=n.user_id
				JOIN workspace_members wm ON wm.workspace_id=n.workspace_id AND wm.user_id=n.user_id
				LEFT JOIN notification_preferences p ON p.user_id=n.user_id
				LEFT JOIN conversation_notification_preferences m ON m.conversation_id=n.conversation_id AND m.user_id=n.user_id
				WHERE n.read_at IS NULL AND n.created_at < now()-$1 * interval '1 second' AND COALESCE(p.email_enabled,true)
				AND NOT COALESCE(m.muted,false)
				AND NOT EXISTS(SELECT 1 FROM notification_deliveries d WHERE d.notification_id=n.id AND d.channel='email' AND d.destination_id=n.user_id)
				ORDER BY n.created_at LIMIT 1 FOR UPDATE OF n SKIP LOCKED`, int64(config.EmailDelay.Seconds())).Scan(&notification, &destination, &email)
		case "native_push":
			err = tx.QueryRow(ctx, `SELECT n.id,s.id,s.token_ciphertext FROM message_notifications n
				JOIN native_push_registrations s ON s.user_id=n.user_id
				JOIN conversation_members cm ON cm.conversation_id=n.conversation_id AND cm.user_id=n.user_id
				JOIN workspace_members wm ON wm.workspace_id=n.workspace_id AND wm.user_id=n.user_id
				LEFT JOIN notification_preferences p ON p.user_id=n.user_id
				LEFT JOIN conversation_notification_preferences m ON m.conversation_id=n.conversation_id AND m.user_id=n.user_id
				WHERE n.read_at IS NULL AND COALESCE(p.push_enabled,true) AND NOT COALESCE(m.muted,false)
				AND NOT EXISTS(SELECT 1 FROM notification_deliveries d WHERE d.notification_id=n.id AND d.channel='native_push'
					AND d.destination_id=s.id AND (d.delivered OR d.retry_after>now()))
				ORDER BY n.created_at LIMIT 1 FOR UPDATE OF n SKIP LOCKED`).Scan(&notification, &destination, &ciphertext)
		case "push":
			err = tx.QueryRow(ctx, `SELECT n.id,s.id,s.subscription_ciphertext FROM message_notifications n
				JOIN push_subscriptions s ON s.user_id=n.user_id
				JOIN conversation_members cm ON cm.conversation_id=n.conversation_id AND cm.user_id=n.user_id
				JOIN workspace_members wm ON wm.workspace_id=n.workspace_id AND wm.user_id=n.user_id
				LEFT JOIN notification_preferences p ON p.user_id=n.user_id
				LEFT JOIN conversation_notification_preferences m ON m.conversation_id=n.conversation_id AND m.user_id=n.user_id
				WHERE n.read_at IS NULL AND COALESCE(p.push_enabled,true) AND NOT COALESCE(m.muted,false)
				AND NOT EXISTS(SELECT 1 FROM notification_deliveries d WHERE d.notification_id=n.id AND d.channel='push'
					AND d.destination_id=s.id AND (d.delivered OR d.retry_after>now()))
				ORDER BY n.created_at LIMIT 1 FOR UPDATE OF n SKIP LOCKED`).Scan(&notification, &destination, &ciphertext)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		delivered := true
		switch channel {
		case "email":
			if err := queue.Enqueue(ctx, tx, jobs.EmailMessage{To: email, Subject: "You have unread Fenlow messages",
				Body: "A workspace message is still unread. Open Fenlow to review your notifications.\n" + webURL + "/workspace"}); err != nil {
				return err
			}
		case "native_push":
			var expired bool
			delivered, expired = native.Send(ctx, store, ciphertext, unreadPushMessage)
			if expired {
				if _, err := tx.Exec(ctx, "DELETE FROM native_push_registrations WHERE id=$1 AND token_ciphertext=$2", destination, ciphertext); err != nil {
					return err
				}
				delivered = true
			}
		case "push":
			delivered = sendBrowserPush(ctx, store, config, ciphertext, unreadPushMessage)
		}
		_, err = tx.Exec(ctx, `INSERT INTO notification_deliveries(notification_id,channel,destination_id,delivered,retry_after)
			VALUES ($1,$2,$3,$4,now()+interval '5 minutes') ON CONFLICT(notification_id,channel,destination_id)
			DO UPDATE SET delivered=EXCLUDED.delivered,retry_after=EXCLUDED.retry_after`, notification, channel, destination, delivered)
		return err
	})
	return found, err
}

func sendBrowserPush(ctx context.Context, store *repositories.Store, config configs.NotificationConfig, ciphertext []byte, message string) bool {
	if len(store.MessageKey) != 32 {
		return false
	}
	raw, err := lib.Open(lib.CustomerAuthenticatorKey(store.MessageKey), ciphertext)
	if err != nil {
		return false
	}
	var sub webpush.Subscription
	if err := json.Unmarshal(raw, &sub); err != nil || !repositories.AllowedPushEndpoint(sub.Endpoint) {
		return false
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("push redirect denied") }}
	payload, err := json.Marshal(map[string]string{"title": "Fenlow", "body": message})
	if err != nil {
		return false
	}
	response, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &webpush.Options{
		HTTPClient: client, Subscriber: config.Subscriber, VAPIDPublicKey: config.PublicKey, VAPIDPrivateKey: config.PrivateKey, TTL: 300,
	})
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()
	return response.StatusCode >= 200 && response.StatusCode < 300
}
