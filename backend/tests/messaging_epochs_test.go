package tests

import (
	"context"
	"errors"
	"sync"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func TestMessagingEpochConcurrentAdvance(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "epoch-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Epoch Studio")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, "INSERT INTO messaging_encryption_groups(conversation_id,group_id,epoch) VALUES ($1,$2,0)", ws.ID, []byte("group"))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repositories.AdvanceMessagingEpoch(ctx, store, ws.ID, 0)
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, appErrors.ErrConflict) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatalf("advanced %d times", success)
	}
}
