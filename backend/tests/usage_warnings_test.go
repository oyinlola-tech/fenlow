package tests

import (
	"context"
	"testing"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/services/billing"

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
