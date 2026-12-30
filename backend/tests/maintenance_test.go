package tests

import (
	"context"
	"testing"

	"github.com/riverqueue/river"

	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/workers"
)

func TestTrialMaintenanceRemovesOnlyExpiredChallenges(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	_, err := store.Pool.Exec(ctx, `INSERT INTO signup_challenge_redemptions(token_hash,expires_at)
		VALUES ($1,now()-interval '1 hour'),($2,now()+interval '1 hour')`, []byte("expired"), []byte("active"))
	if err != nil {
		t.Fatal(err)
	}
	worker := &workers.Maintenance{Store: store}
	job := &river.Job[jobs.MaintenanceArgs]{Args: jobs.MaintenanceArgs{Task: jobs.TrialMaintenance}}
	for range 2 {
		if err := worker.Work(ctx, job); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	var remaining []byte
	err = store.Pool.QueryRow(ctx, "SELECT count(*) FROM signup_challenge_redemptions").Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("expected one live challenge, got %d: %v", count, err)
	}
	err = store.Pool.QueryRow(ctx, "SELECT token_hash FROM signup_challenge_redemptions").Scan(&remaining)
	if err != nil || string(remaining) != "active" {
		t.Fatalf("unexpected remaining challenge: %v", err)
	}
}
