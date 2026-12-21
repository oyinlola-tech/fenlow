package tests

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/trials"
	workspace "fenlow/backend/internal/services/workspaces/commands"
)

func createTrialWorkspace(ctx context.Context, store *repositories.Store, user uuid.UUID, name string) (dbgen.Workspace, error) {
	ws, err := workspace.CreateWorkspace(ctx, store, user, name)
	if err != nil {
		return ws, err
	}
	ws.TrialEndsAt = time.Now().UTC().Add(constants.TrialDuration)
	_, err = store.Pool.Exec(ctx, "UPDATE workspaces SET trial_ends_at=$2 WHERE id=$1", ws.ID, ws.TrialEndsAt)
	return ws, err
}

func TestTrialSelectionIsLimitedAndIdempotent(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	for i := range 9 {
		user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
			Email: fmt.Sprintf("candidate%d@example.test", i), DisplayName: "Candidate", PasswordHash: "unused",
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now(), signup_security_passed=true WHERE id=$1", user.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO trial_campaigns(starts_at,closes_at,max_winners) VALUES (now()-interval '1 day',now()+interval '1 second',5)"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE trial_campaigns SET starts_at=starts_at-interval '2 days', closes_at=now()"); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		group.Add(1)
		go func() { defer group.Done(); errs <- trials.SelectDue(ctx, store) }()
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := trials.AssignSelected(ctx, store); err != nil {
		t.Fatal(err)
	}
	if err := trials.SelectDue(ctx, store); err != nil {
		t.Fatal(err)
	}
	if err := trials.AssignSelected(ctx, store); err != nil {
		t.Fatal(err)
	}
	var awards, candidates int
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM trial_awards WHERE status='active'").Scan(&awards); err != nil {
		t.Fatal(err)
	}
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM trial_candidates").Scan(&candidates); err != nil {
		t.Fatal(err)
	}
	if awards != 5 || candidates != 9 {
		t.Fatalf("awards=%d candidates=%d", awards, candidates)
	}
}

func TestNewWorkspaceHasNoAutomaticTrial(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: "owner@example.test", DisplayName: "Owner", PasswordHash: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := workspace.CreateWorkspace(ctx, store, user.ID, "Studio")
	if err != nil {
		t.Fatal(err)
	}
	if ws.TrialEndsAt.After(time.Now()) {
		t.Fatal("unselected user received a trial")
	}
}
