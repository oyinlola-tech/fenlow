package trials

import (
	"context"

	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
)

func lockUser(ctx context.Context, tx pgx.Tx, user uuid.UUID) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 714209332))", user.String())
	return err
}

func WorkspaceExpiry(ctx context.Context, tx pgx.Tx, user uuid.UUID) (time.Time, error) {
	if err := lockUser(ctx, tx, user); err != nil {
		return time.Time{}, err
	}
	var expiry time.Time
	err := tx.QueryRow(ctx, `SELECT expires_at FROM trial_awards WHERE user_id=$1
		AND status='active' AND workspace_id IS NULL AND expires_at > now() FOR UPDATE`, user).Scan(&expiry)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Unix(0, 0).UTC(), nil
	}
	return expiry, err
}

func BindWorkspace(ctx context.Context, tx pgx.Tx, user, workspace uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE trial_awards SET workspace_id=$2 WHERE user_id=$1
		AND status='active' AND workspace_id IS NULL AND expires_at > now()`, user, workspace)
	return err
}

func AssignSelected(ctx context.Context, store *repositories.Store) error {
	return store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT id,user_id,campaign_id FROM trial_awards WHERE status='selected' ORDER BY id")
		if err != nil {
			return err
		}
		type award struct{ id, user, campaign uuid.UUID }
		var awards []award
		for rows.Next() {
			var a award
			if err := rows.Scan(&a.id, &a.user, &a.campaign); err != nil {
				rows.Close()
				return err
			}
			awards = append(awards, a)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, a := range awards {
			if err := lockUser(ctx, tx, a.user); err != nil {
				return err
			}
			var locked uuid.UUID
			err := tx.QueryRow(ctx, "SELECT id FROM trial_awards WHERE id=$1 AND status='selected' FOR UPDATE", a.id).Scan(&locked)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			var workspace *uuid.UUID
			var existing uuid.UUID
			err = tx.QueryRow(ctx, "SELECT id FROM workspaces WHERE owner_id=$1 FOR UPDATE", a.user).Scan(&existing)
			if err == nil {
				workspace = &existing
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE trial_awards SET status='active', starts_at=now(),
				expires_at=now() + interval '1 month', workspace_id=$2 WHERE id=$1`,
				a.id, workspace); err != nil {
				return err
			}
			if workspace != nil {
				if _, err := tx.Exec(ctx, "UPDATE workspaces SET trial_ends_at=(SELECT expires_at FROM trial_awards WHERE id=$1) WHERE id=$2", a.id, existing); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, "INSERT INTO trial_events(campaign_id,user_id,outcome,reason) VALUES ($1,$2,'awarded','Trial entitlement assigned')", a.campaign, a.user); err != nil {
				return err
			}
		}
		return nil
	})
}
