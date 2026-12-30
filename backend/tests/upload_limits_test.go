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
	"fenlow/backend/internal/services/billing"
	billingCommands "fenlow/backend/internal/services/billing/commands"
	billingQueries "fenlow/backend/internal/services/billing/queries"
	storage "fenlow/backend/internal/services/storage/commands"
)

func TestUploadLimitsSerializeReservations(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "upload-limits@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createTrialWorkspace(ctx, store, user.ID, "Upload limits")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := billingQueries.GetUploadLimits(ctx, store, workspace.ID, uuid.New()); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember read: %v", err)
	}
	if err := billingCommands.SetUploadLimits(ctx, store, workspace.ID, user.ID, "", billing.UploadLimits{}); !errors.Is(err, appErrors.ErrUnauthenticated) {
		t.Fatalf("unverified update: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO workspace_upload_limits(workspace_id,monthly_max_files) VALUES ($1,1)", workspace.ID); err != nil {
		t.Fatal(err)
	}
	placement := storage.Placement{Provider: enums.StorageR2, Bucket: "test-private"}
	results := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			_, err := storage.ReserveStorage(ctx, store, workspace.ID, user.ID, placement, 1, strings.Repeat("a", 64))
			results <- err
		}()
	}
	group.Wait()
	close(results)
	success, limited := 0, 0
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, appErrors.ErrLimitReached):
			limited++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || limited != 1 {
		t.Fatalf("success %d, limited %d", success, limited)
	}
}
