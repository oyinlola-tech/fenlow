package commands

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/administration"
)

func ReviewSignup(ctx context.Context, service *administration.Service, actor, user uuid.UUID, excluded bool, proof Proof) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.TrialsManage, proof); err != nil {
			return err
		}
		if err := repositories.LockEligibilityReview(ctx, tx); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)", user).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return appErrors.ErrNotFound
		}
		if excluded {
			var awarded bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM trial_awards WHERE user_id=$1 AND status <> 'disqualified')", user).Scan(&awarded); err != nil {
				return err
			}
			if awarded {
				return appErrors.ErrConflict
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO signup_eligibility_reviews(user_id,excluded,reviewed_by,reason)
			VALUES ($1,$2,$3,$4) ON CONFLICT (user_id) DO UPDATE SET excluded=EXCLUDED.excluded,
			reviewed_by=EXCLUDED.reviewed_by, reason=EXCLUDED.reason, reviewed_at=now()`, user, excluded, actor, proof.Reason); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO signup_review_events(user_id,actor_id,excluded,reason) VALUES ($1,$2,$3,$4)", user, actor, excluded, proof.Reason); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "signup.eligibility_reviewed", user.String(), proof.Reason)
	})
}
