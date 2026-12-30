package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func LockEligibilityReview(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(714209335)")
	return err
}

func FreezeTrialEligibility(ctx context.Context, tx pgx.Tx, campaign uuid.UUID, start, end time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO trial_eligibility_snapshots(campaign_id,user_id,outcome,reason)
		SELECT $1, u.id,
		CASE WHEN u.verified_at IS NULL OR u.verified_at >= $3 OR NOT u.signup_security_passed
			OR COALESCE(r.excluded,false) OR EXISTS(SELECT 1 FROM trial_awards a WHERE a.user_id=u.id)
			THEN 'ineligible' ELSE 'eligible' END,
		CASE WHEN u.verified_at IS NULL OR u.verified_at >= $3 THEN 'email_unverified_at_close'
			WHEN NOT u.signup_security_passed THEN 'signup_security_incomplete'
			WHEN COALESCE(r.excluded,false) THEN 'staff_review_excluded'
			WHEN EXISTS(SELECT 1 FROM trial_awards a WHERE a.user_id=u.id) THEN 'prior_award'
			ELSE 'requirements_met' END
		FROM users u LEFT JOIN signup_eligibility_reviews r ON r.user_id=u.id
		WHERE u.created_at >= $2 AND u.created_at < $3`, campaign, start, end)
	return err
}
