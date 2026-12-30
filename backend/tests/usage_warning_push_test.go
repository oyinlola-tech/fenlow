package tests

import (
	"context"
	"testing"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/workers"

	"github.com/jackc/pgx/v5"
)

type warningPushRecorder struct {
	messages []string
	success  bool
}

func (r *warningPushRecorder) Send(_ context.Context, _ *repositories.Store, _ []byte, message string) (bool, bool) {
	r.messages = append(r.messages, message)
	return r.success, false
}

func TestStorageWarningNativePushDelivery(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "warning-push@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createTrialWorkspace(ctx, store, owner.ID, "Push warning studio")
	if err != nil {
		t.Fatal(err)
	}
	err = store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		return billing.RecordUsage(ctx, tx, workspace.ID, workspace.TrialEndsAt, constants.TrialBytes*80/100)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repositories.SaveNativePush(ctx, store, owner.ID, "android", "example-warning-push-token-123456789"); err != nil {
		t.Fatal(err)
	}
	sender := &warningPushRecorder{success: true}
	deliver := func() bool {
		t.Helper()
		found, err := workers.DeliverUsageWarningPush(ctx, store, configs.NotificationConfig{}, sender, "native_push")
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	if deliver() {
		t.Fatal("unverified owner received push")
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now() WHERE id=$1", owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "INSERT INTO notification_preferences(user_id,push_enabled) VALUES ($1,false)", owner.ID); err != nil {
		t.Fatal(err)
	}
	if deliver() {
		t.Fatal("disabled push was delivered")
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE notification_preferences SET push_enabled=true WHERE user_id=$1", owner.ID); err != nil {
		t.Fatal(err)
	}
	sender.success = false
	if !deliver() || deliver() {
		t.Fatal("failed delivery should be deferred")
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE storage_warning_push_deliveries SET retry_after=now()"); err != nil {
		t.Fatal(err)
	}
	sender.success = true
	if !deliver() || deliver() || len(sender.messages) != 2 {
		t.Fatal("successful retry should prevent duplicate delivery")
	}
}
