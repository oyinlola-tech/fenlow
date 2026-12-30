package tests

import (
	"context"
	"testing"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/workers"

	"github.com/jackc/pgx/v5"
)

func TestUsageWarningsAreWorkspaceScopedAndIdempotent(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "usage-warnings@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createTrialWorkspace(ctx, store, owner.ID, "Warnings Studio")
	if err != nil {
		t.Fatal(err)
	}
	err = store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		for range 2 {
			if err := billing.RecordUsage(ctx, tx, workspace.ID, workspace.TrialEndsAt, constants.TrialBytes*95/100); err != nil {
				return err
			}
		}
		warnings, err := billing.ListUsageWarnings(ctx, tx, workspace.ID)
		if err != nil {
			return err
		}
		if len(warnings) != 2 || warnings[0].ThresholdPercent != 95 || warnings[1].ThresholdPercent != 80 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUsageWarningEmailIsQueuedOnceForVerifiedOwner(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "warning-email@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createTrialWorkspace(ctx, store, owner.ID, "Email Warnings Studio")
	if err != nil {
		t.Fatal(err)
	}
	err = store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		return billing.RecordUsage(ctx, tx, workspace.ID, workspace.TrialEndsAt, constants.TrialBytes*95/100)
	})
	if err != nil {
		t.Fatal(err)
	}
	queue := &emailRecorder{}
	if found, err := workers.DeliverUsageWarning(ctx, store, queue, "https://fenlow.example"); err != nil || found {
		t.Fatalf("unverified owner: %v, %v", found, err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now() WHERE id=$1", owner.ID); err != nil {
		t.Fatal(err)
	}
	if found, err := workers.DeliverUsageWarning(ctx, store, queue, "https://fenlow.example"); err != nil || !found {
		t.Fatalf("verified owner: %v, %v", found, err)
	}
	if found, err := workers.DeliverUsageWarning(ctx, store, queue, "https://fenlow.example"); err != nil || found {
		t.Fatalf("duplicate delivery: %v, %v", found, err)
	}
	if len(queue.messages) != 1 || queue.messages[0].To != "warning-email@example.test" {
		t.Fatal("expected one email to the owner")
	}
}
