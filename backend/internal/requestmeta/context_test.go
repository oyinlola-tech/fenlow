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

func TestVerifiedNativeRequiresVerifiedEvidence(t *testing.T) {
	for _, tc := range []struct {
		source    Source
		decision  string
		challenge string
		valid     bool
	}{
		{Mobile, "ios_app_attest", "passed", true},
		{Mobile, "android_integrity", "passed", true},
		{Desktop, "native_attestation", "passed", true},
		{Mobile, "native_attestation", "failed", false},
		{Mobile, "observed", "passed", false},
		{Web, "native_attestation", "passed", false},
	} {
		meta := &Request{Source: tc.source, Decision: tc.decision, Challenge: tc.challenge}
		if meta.VerifiedNative() != tc.valid {
			t.Errorf("source=%s decision=%s challenge=%s", tc.source, tc.decision, tc.challenge)
		}
	}
	var missing *Request
	if missing.VerifiedNative() {
		t.Fatal("missing request cannot be verified")
	}
}
