package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/administration"
)

func CreateTrialCampaign(ctx context.Context, service *administration.Service, actor uuid.UUID, start, end time.Time, max int, proof Proof) error {
	if !end.After(start) || !end.After(time.Now()) || max < 1 || max > 5 {
		return appErrors.ErrInvalid
	}
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.TrialsManage, proof); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(714209333)"); err != nil {
			return err
		}
		var overlap bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM trial_campaigns WHERE status='open' AND starts_at < $2 AND closes_at > $1)", start, end).Scan(&overlap); err != nil {
			return err
		}
		if overlap {
			return appErrors.ErrConflict
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, "INSERT INTO trial_campaigns(starts_at,closes_at,max_winners) VALUES ($1,$2,$3) RETURNING id", start, end, max).Scan(&id); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "trials.created", id.String(), proof.Reason)
	})
}

func CloseTrialCampaign(ctx context.Context, service *administration.Service, actor, campaign uuid.UUID, proof Proof) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.TrialsManage, proof); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE trial_campaigns SET closes_at=GREATEST(starts_at + interval '1 microsecond', now()) WHERE id=$1 AND status='open' AND starts_at < now()", campaign)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return appErrors.ErrInvalid
		}
		return recordAction(ctx, service, q, tx, actor, "trials.closed", campaign.String(), proof.Reason)
	})
}

func DisqualifyTrial(ctx context.Context, service *administration.Service, actor, award uuid.UUID, proof Proof) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.TrialsManage, proof); err != nil {
			return err
		}
		if err := repositories.LockEligibilityReview(ctx, tx); err != nil {
			return err
		}
		var campaign, user uuid.UUID
		var slot int
		var workspace *uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT campaign_id,user_id,slot,workspace_id FROM trial_awards WHERE id=$1 AND status IN ('selected','active') FOR UPDATE", award).Scan(&campaign, &user, &slot, &workspace); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT id FROM trial_campaigns WHERE id=$1 FOR UPDATE", campaign); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE trial_awards SET status='disqualified' WHERE id=$1", award); err != nil {
			return err
		}
		if workspace != nil {
			if _, err := tx.Exec(ctx, "UPDATE workspaces SET trial_ends_at=LEAST(trial_ends_at,now()) WHERE id=$1", *workspace); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "INSERT INTO trial_events(campaign_id,user_id,actor_id,outcome,reason) VALUES ($1,$2,$3,'disqualified',$4)", campaign, user, actor, proof.Reason); err != nil {
			return err
		}
		var replacement uuid.UUID
		err := tx.QueryRow(ctx, `SELECT c.user_id FROM trial_candidates c JOIN users u ON u.id=c.user_id
			WHERE c.campaign_id=$1 AND u.verified_at IS NOT NULL AND u.signup_security_passed
			AND NOT EXISTS (SELECT 1 FROM signup_eligibility_reviews r WHERE r.user_id=u.id AND r.excluded)
			AND NOT EXISTS (SELECT 1 FROM trial_awards a WHERE a.user_id=c.user_id)
			ORDER BY c.rank LIMIT 1`, campaign).Scan(&replacement)
		if err == pgx.ErrNoRows {
			return recordAction(ctx, service, q, tx, actor, "trials.disqualified", award.String(), proof.Reason)
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO trial_awards(campaign_id,user_id,slot,status) VALUES ($1,$2,$3,'selected')", campaign, replacement, slot); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO trial_events(campaign_id,user_id,actor_id,outcome,reason) VALUES ($1,$2,$3,'replacement',$4)", campaign, replacement, actor, proof.Reason); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "trials.disqualified", award.String(), proof.Reason)
	})
}
