package workers

import (
	"context"
	"log/slog"
	"time"

	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/trials"
)

func RunTrialCampaigns(ctx context.Context, store *repositories.Store) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if _, err := store.Pool.Exec(ctx, "DELETE FROM signup_challenge_redemptions WHERE expires_at <= now()"); err != nil {
			slog.Error("signup challenge cleanup failed")
		}
		if _, err := store.Pool.Exec(ctx, "DELETE FROM password_reset_tokens WHERE expires_at <= now()"); err != nil {
			slog.Error("password reset cleanup failed")
		}
		if err := trials.SelectDue(ctx, store); err != nil {
			slog.Error("trial selection failed")
		} else if err := trials.AssignSelected(ctx, store); err != nil {
			slog.Error("trial entitlement assignment failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
