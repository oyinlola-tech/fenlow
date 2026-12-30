package workers

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
)

const storageWarningPushMessage = "Your workspace reached a storage limit threshold. Review billing in Fenlow."

type UsageWarningNativeSender interface {
	Send(context.Context, *repositories.Store, []byte, string) (bool, bool)
}

func DeliverUsageWarningPush(ctx context.Context, store *repositories.Store, config configs.NotificationConfig, native UsageWarningNativeSender, channel string) (bool, error) {
	var destinations string
	switch channel {
	case "push":
		destinations = "push_subscriptions"
	case "native_push":
		if native == nil {
			return false, errors.New("native push is not configured")
		}
		destinations = "native_push_registrations"
	default:
		return false, errors.New("unsupported storage warning channel")
	}
	found := false
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var workspace, destination uuid.UUID
		var period time.Time
		var threshold int
		var ciphertext []byte
		column := "subscription_ciphertext"
		if channel == "native_push" {
			column = "token_ciphertext"
		}
		query := `SELECT s.workspace_id,s.period_start,s.threshold_percent,d.id,d.` + column + `
			FROM storage_usage_warnings s
			JOIN workspace_members m ON m.workspace_id=s.workspace_id AND m.role='owner'
			JOIN users u ON u.id=m.user_id AND u.verified_at IS NOT NULL
			JOIN ` + destinations + ` d ON d.user_id=u.id
			LEFT JOIN notification_preferences p ON p.user_id=u.id
			WHERE COALESCE(p.push_enabled,true) AND NOT EXISTS (
				SELECT 1 FROM storage_warning_push_deliveries x
				WHERE x.workspace_id=s.workspace_id AND x.period_start=s.period_start
				AND x.threshold_percent=s.threshold_percent AND x.channel=$1 AND x.destination_id=d.id
				AND (x.delivered OR x.retry_after>now()))
			ORDER BY s.created_at,s.threshold_percent DESC,d.id
			LIMIT 1 FOR UPDATE OF s SKIP LOCKED`
		err := tx.QueryRow(ctx, query, channel).Scan(&workspace, &period, &threshold, &destination, &ciphertext)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		var delivered, expired bool
		if channel == "native_push" {
			delivered, expired = native.Send(ctx, store, ciphertext, storageWarningPushMessage)
			if expired {
				if _, err := tx.Exec(ctx, "DELETE FROM native_push_registrations WHERE id=$1 AND token_ciphertext=$2", destination, ciphertext); err != nil {
					return err
				}
				delivered = true
			}
		} else {
			delivered = sendBrowserPush(ctx, store, config, ciphertext, storageWarningPushMessage)
		}
		_, err = tx.Exec(ctx, `INSERT INTO storage_warning_push_deliveries
			(workspace_id,period_start,threshold_percent,channel,destination_id,delivered,retry_after)
			VALUES ($1,$2,$3,$4,$5,$6,now()+interval '5 minutes')
			ON CONFLICT(workspace_id,period_start,threshold_percent,channel,destination_id)
			DO UPDATE SET delivered=EXCLUDED.delivered,retry_after=EXCLUDED.retry_after`,
			workspace, period, threshold, channel, destination, delivered)
		return err
	})
	return found, err
}
