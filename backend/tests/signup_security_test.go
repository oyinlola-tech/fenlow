package tests

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/services/signup"
)

type successfulChallenge struct{}

func (successfulChallenge) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
		Body: io.NopCloser(strings.NewReader(`{"success":true,"action":"web_signup","hostname":"fenlow.example"}`))}, nil
}

func TestSignupChallengeCannotBeReplayed(t *testing.T) {
	store := testStore(t)
	verifier := signup.Verifier{Store: store, Config: configs.Turnstile{Secret: "test", Hostname: "fenlow.example"},
		Client: &http.Client{Transport: successfulChallenge{}}}
	if err := verifier.VerifyAction(context.Background(), "same-token", "web_signup"); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyAction(context.Background(), "same-token", "web_signup"); err == nil {
		t.Fatal("replayed token accepted")
	}
}
