package tests

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/trials"
)

func TestTrialEligibilitySnapshotRecordsExclusions(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: "excluded@example.test", DisplayName: "Candidate", PasswordHash: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	staff, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: "reviewer@example.test", DisplayName: "Reviewer", PasswordHash: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	staffStore := repositories.NewStaffStore(store.Pool)
	if err := staffStore.Queries.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{UserID: staff.ID, Role: "super_admin", SecretCiphertext: []byte("test"), LastCounter: -1}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now(),signup_security_passed=true WHERE id=$1", user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO signup_eligibility_reviews(user_id,excluded,reviewed_by,reason) VALUES ($1,true,$2,'Confirmed duplicate')", user.ID, staff.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO trial_campaigns(starts_at,closes_at,max_winners) VALUES (now()-interval '1 day',now(),5)"); err != nil {
		t.Fatal(err)
	}
	if err := trials.SelectDue(ctx, store); err != nil {
		t.Fatal(err)
	}
	var outcome, reason string
	if err := store.Pool.QueryRow(ctx, "SELECT outcome,reason FROM trial_eligibility_snapshots WHERE user_id=$1", user.ID).Scan(&outcome, &reason); err != nil {
		t.Fatal(err)
	}
	if outcome != "ineligible" || reason != "staff_review_excluded" {
		t.Fatalf("%s %s", outcome, reason)
	}
	var count int
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM trial_awards WHERE user_id=$1", user.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("excluded user awarded")
	}
}

func TestSmallCampaignDoesNotInventWinners(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	for _, email := range []string{"one@example.test", "two@example.test"} {
		user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: email, DisplayName: "Candidate", PasswordHash: "unused"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now(),signup_security_passed=true WHERE id=$1", user.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO trial_campaigns(starts_at,closes_at,max_winners) VALUES (now()-interval '1 day',now(),5)"); err != nil {
		t.Fatal(err)
	}
	if err := trials.SelectDue(ctx, store); err != nil {
		t.Fatal(err)
	}
	if err := trials.AssignSelected(ctx, store); err != nil {
		t.Fatal(err)
	}
	if err := trials.SelectDue(ctx, store); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM trial_awards WHERE status='active'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("awards=%d", count)
	}
}

func TestSimilarAddressesAreSignalsNotExclusions(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	for _, email := range []string{"creator@example.test", "creator+studio@example.test"} {
		err := store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
			if err := repositories.LockSignupAddress(ctx, tx, email); err != nil {
				return err
			}
			user, err := q.CreateUser(ctx, dbgen.CreateUserParams{Email: email, DisplayName: "Candidate", PasswordHash: "unused"})
			if err != nil {
				return err
			}
			if err := repositories.RecordSimilarSignup(ctx, tx, user.ID, email); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, "UPDATE users SET verified_at=now(),signup_security_passed=true WHERE id=$1", user.ID)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO trial_campaigns(starts_at,closes_at,max_winners) VALUES (now()-interval '1 day',now(),5)"); err != nil {
		t.Fatal(err)
	}
	if err := trials.SelectDue(ctx, store); err != nil {
		t.Fatal(err)
	}
	var signals, eligible int
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM signup_risk_signals").Scan(&signals); err != nil {
		t.Fatal(err)
	}
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM trial_eligibility_snapshots WHERE outcome='eligible'").Scan(&eligible); err != nil {
		t.Fatal(err)
	}
	if signals != 2 || eligible != 2 {
		t.Fatalf("signals=%d eligible=%d", signals, eligible)
	}
}
