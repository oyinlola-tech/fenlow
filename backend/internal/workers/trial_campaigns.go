package workers

import (
	"context"
	"errors"

	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/trials"
)

func maintainTrials(ctx context.Context, store *repositories.Store) error {
	_, challengeErr := store.Pool.Exec(ctx, "DELETE FROM signup_challenge_redemptions WHERE expires_at <= now()")
	_, resetErr := store.Pool.Exec(ctx, "DELETE FROM password_reset_tokens WHERE expires_at <= now()")
	selectionErr := trials.SelectDue(ctx, store)
	var assignmentErr error
	if selectionErr == nil {
		assignmentErr = trials.AssignSelected(ctx, store)
	}
	return errors.Join(challengeErr, resetErr, selectionErr, assignmentErr)
}
