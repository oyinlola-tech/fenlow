package workers

import (
	"context"
	"log/slog"
	"time"

	"fenlow/backend/internal/repositories"
)

func RunRequestAuditRetention(ctx context.Context, store *repositories.Store, retention time.Duration) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		_, err := store.Pool.Exec(ctx, `DELETE FROM request_audit WHERE id IN (
			SELECT id FROM request_audit WHERE started_at < $1 ORDER BY started_at LIMIT 10000
		)`, time.Now().UTC().Add(-retention))
		if err != nil {
			slog.Error("request audit retention failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
