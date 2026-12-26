package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/billing/commands"
)

func TestSubscriptionEventsPreserveEntitlement(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "subscription-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Subscription Studio")
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	_, err = store.Pool.Exec(ctx, `INSERT INTO fixed_subscriptions
		(id,workspace_id,actor_id,product_id,currency,amount_minor,max_bytes,rate_minor_per_gb,status)
		VALUES ($1,$2,$3,'prod_test','USD',1200,12000000000,100,'pending')`, id, ws.ID, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	event := payments.SubscriptionEvent{
		ID: "evt_test", Reference: id.String(), SubscriptionID: "sub_test", CustomerID: "cust_test",
		ProductID: "prod_test", Currency: "USD", AmountMinor: 1200, Status: "active",
		PeriodEnd: now.AddDate(0, 1, 0), UpdatedAt: now,
	}
	service := &billing.Service{Store: store}
	bad := event
	bad.AmountMinor++
	if err := commands.ApplySubscriptionEvent(ctx, service, bad); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("accepted wrong price: %v", err)
	}
	for range 2 {
		if err := commands.ApplySubscriptionEvent(ctx, service, event); err != nil {
			t.Fatal(err)
		}
	}
	canceled := event
	canceled.Status, canceled.UpdatedAt = "canceled", now.Add(time.Minute)
	if err := commands.ApplySubscriptionEvent(ctx, service, canceled); err != nil {
		t.Fatal(err)
	}
	if err := commands.ApplySubscriptionEvent(ctx, service, event); err != nil {
		t.Fatal(err)
	}
	var status string
	var until time.Time
	if err := store.Pool.QueryRow(ctx, `SELECT s.status,b.paid_until FROM fixed_subscriptions s
		JOIN billing_accounts b ON b.workspace_id=s.workspace_id WHERE s.id=$1`, id).Scan(&status, &until); err != nil {
		t.Fatal(err)
	}
	if status != "canceled" || !until.Equal(event.PeriodEnd) {
		t.Fatalf("unexpected entitlement: %s %s", status, until)
	}
}
