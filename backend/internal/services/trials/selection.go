package trials

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
)

const Algorithm = "crypto-fisher-yates-v1"

func shuffle(ids []uuid.UUID) error {
	for i := len(ids) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := int(n.Int64())
		ids[i], ids[j] = ids[j], ids[i]
	}
	return nil
}

func SelectDue(ctx context.Context, store *repositories.Store) error {
	return store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		if err := repositories.LockEligibilityReview(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, "SELECT id, starts_at, closes_at, max_winners FROM trial_campaigns WHERE status = 'open' AND closes_at <= now() ORDER BY closes_at FOR UPDATE SKIP LOCKED")
		if err != nil {
			return err
		}
		type campaign struct {
			id         uuid.UUID
			start, end time.Time
			max        int
		}
		var campaigns []campaign
		for rows.Next() {
			var c campaign
			if err := rows.Scan(&c.id, &c.start, &c.end, &c.max); err != nil {
				rows.Close()
				return err
			}
			campaigns = append(campaigns, c)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, c := range campaigns {
			if err := selectCampaign(ctx, tx, c.id, c.start, c.end, c.max); err != nil {
				return err
			}
		}
		return nil
	})
}

func selectCampaign(ctx context.Context, tx pgx.Tx, id uuid.UUID, start, end time.Time, max int) error {
	if err := repositories.FreezeTrialEligibility(ctx, tx, id, start, end); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, "SELECT user_id FROM trial_eligibility_snapshots WHERE campaign_id=$1 AND outcome='eligible' ORDER BY user_id", id)
	if err != nil {
		return err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var user uuid.UUID
		if err := rows.Scan(&user); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, user)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if err := shuffle(ids); err != nil {
		return err
	}
	for i, user := range ids {
		if _, err := tx.Exec(ctx, "INSERT INTO trial_candidates(campaign_id,user_id,rank,eligibility) VALUES ($1,$2,$3,'eligible')", id, user, i+1); err != nil {
			return err
		}
		if i < max {
			if _, err := tx.Exec(ctx, "INSERT INTO trial_awards(campaign_id,user_id,slot,status) VALUES ($1,$2,$3,'selected')", id, user, i+1); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "INSERT INTO trial_events(campaign_id,user_id,outcome,reason) VALUES ($1,$2,'selected','Random campaign draw')", id, user); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, "UPDATE trial_campaigns SET status='closed', selected_at=now(), candidate_count=$2, algorithm_version=$3, execution_source='worker' WHERE id=$1", id, len(ids), Algorithm)
	return err
}
