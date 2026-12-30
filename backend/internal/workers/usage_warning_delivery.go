package workers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
)

func DeliverUsageWarning(ctx context.Context, store *repositories.Store, queue jobs.EmailSender, webURL string) (bool, error) {
	found := false
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var workspace uuid.UUID
		var email string
		err := tx.QueryRow(ctx, `SELECT w.id,u.email FROM workspaces w
			JOIN workspace_members m ON m.workspace_id=w.id AND m.role='owner'
			JOIN users u ON u.id=m.user_id AND u.verified_at IS NOT NULL
			LEFT JOIN notification_preferences p ON p.user_id=u.id
			WHERE COALESCE(p.email_enabled,true) AND EXISTS (
				SELECT 1 FROM storage_usage_warnings s WHERE s.workspace_id=w.id
				AND s.email_queued_at IS NULL)
			ORDER BY w.id LIMIT 1 FOR UPDATE OF w SKIP LOCKED`).Scan(&workspace, &email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var percent int64
		var period time.Time
		if err := tx.QueryRow(ctx, `SELECT period_start,max(threshold_percent) FROM storage_usage_warnings
			WHERE workspace_id=$1 AND email_queued_at IS NULL GROUP BY period_start
			ORDER BY period_start LIMIT 1`, workspace).Scan(&period, &percent); err != nil {
			return err
		}
		message := jobs.EmailMessage{To: email, Subject: "Fenlow workspace storage warning",
			Body: fmt.Sprintf("Your workspace reached %d%% of its storage limit during %s. Review your storage and billing settings in Fenlow. Existing files remain available.\n%s/workspace", percent, period.UTC().Format("January 2006"), webURL)}
		if err := queue.Enqueue(ctx, tx, message); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE storage_usage_warnings SET email_queued_at=now()
			WHERE workspace_id=$1 AND period_start=$2 AND email_queued_at IS NULL`, workspace, period)
		found = err == nil
		return err
	})
	return found, err
}
