package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/trials"
)

func TestTrialDisqualificationUsesFrozenReplacement(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	for i := range 7 {
		u, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: fmt.Sprintf("user%d@example.test", i), DisplayName: "Candidate", PasswordHash: "unused"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now(),signup_security_passed=true WHERE id=$1", u.ID); err != nil {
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
	var award uuid.UUID
	if err := store.Pool.QueryRow(ctx, "SELECT id FROM trial_awards WHERE slot=1").Scan(&award); err != nil {
		t.Fatal(err)
	}
	key := []byte("01234567890123456789012345678901")
	secret := []byte("12345678901234567890")
	sealed, err := lib.Seal(key, secret)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := lib.HashPassword("a-long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	staff, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: "staff@example.test", DisplayName: "Staff", PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	staffStore := repositories.NewStaffStore(store.Pool)
	if err := staffStore.Queries.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{UserID: staff.ID, Role: "super_admin", SecretCiphertext: sealed, LastCounter: -1}); err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Store: staffStore, Config: configs.StaffConfig{Key: key, SecurityEmail: "security@example.test"}, Emails: &emailRecorder{}}
	proof := commands.Proof{Password: "a-long-password-123", Code: testMFACode(secret, time.Now().Unix()/30), Reason: "Verified eligibility violation", Confirmation: "CONFIRM"}
	if err := commands.DisqualifyTrial(ctx, service, staff.ID, award, proof); err != nil {
		t.Fatal(err)
	}
	var active, disqualified int
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FILTER (WHERE status IN ('active','selected')),count(*) FILTER (WHERE status='disqualified') FROM trial_awards").Scan(&active, &disqualified); err != nil {
		t.Fatal(err)
	}
	if active != 5 || disqualified != 1 {
		t.Fatalf("active=%d disqualified=%d", active, disqualified)
	}
}
