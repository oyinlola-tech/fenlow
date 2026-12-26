package requestmeta

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestAuthenticatedRecordsVerifiedActor(t *testing.T) {
	id := uuid.New()
	meta := &Request{Source: Web}
	ctx := With(context.Background(), meta)
	Authenticated(ctx, id)
	if meta.Actor != id || meta.AuthOutcome != "authenticated" {
		t.Fatal("authenticated actor was not recorded")
	}
	Authenticated(context.Background(), id)
}
