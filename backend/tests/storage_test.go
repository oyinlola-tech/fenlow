package tests

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	storage "fenlow/backend/internal/services/storage/commands"
	"fenlow/backend/internal/services/storage/queries"
)

func TestStorageReservationsAreAtomic(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "storage-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Storage Studio")
	if err != nil {
		t.Fatal(err)
	}
	placement := storage.Placement{Provider: enums.StorageR2, Bucket: "test-private"}
	checksum := strings.Repeat("a", 64)
	var group sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			_, err := storage.ReserveStorage(ctx, store, ws.ID, user.ID, placement, 1_500_000_000, checksum)
			results <- err
		}()
	}
	group.Wait()
	close(results)
	successes, rejected := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, appErrors.ErrLimitReached):
			rejected++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("successes %d, rejected %d", successes, rejected)
	}
	usage, err := queries.WorkspaceUsage(ctx, store, ws.ID, user.ID)
	if err != nil || usage.ReservedBytes != 1_500_000_000 {
		t.Fatalf("usage: %v %v", usage, err)
	}
	if _, err := storage.ReserveStorage(ctx, store, ws.ID, uuid.New(), placement, 1, checksum); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember reservation: %v", err)
	}
}
