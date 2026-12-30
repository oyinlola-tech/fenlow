package tests

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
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
	token, hash, err := lib.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.CreateSession(ctx, dbgen.CreateSessionParams{
		TokenHash: hash, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE sessions SET sensitive_verified_at=now() WHERE token_hash=$1", hash); err != nil {
		t.Fatal(err)
	}
	maxFiles := int64(1)
	if err := billingCommands.SetUploadLimits(ctx, store, workspace.ID, user.ID, token, billing.UploadLimits{MonthlyMaxFiles: &maxFiles}); err != nil {
		t.Fatal(err)
	}
	limits, err := billingQueries.GetUploadLimits(ctx, store, workspace.ID, user.ID)
	if err != nil || limits.MonthlyMaxFiles == nil || *limits.MonthlyMaxFiles != maxFiles {
		t.Fatalf("saved limits: %v %v", limits, err)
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
	maxBytes := int64(2)
	if err := billingCommands.SetUploadLimits(ctx, store, workspace.ID, user.ID, token, billing.UploadLimits{MonthlyMaxBytes: &maxBytes}); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.ReserveStorage(ctx, store, workspace.ID, user.ID, placement, 2, strings.Repeat("b", 64)); !errors.Is(err, appErrors.ErrLimitReached) {
		t.Fatalf("byte limit: %v", err)
	}
	if _, err := storage.ReserveStorage(ctx, store, workspace.ID, user.ID, placement, 1, strings.Repeat("b", 64)); err != nil {
		t.Fatalf("within byte limit: %v", err)
	}
}
