package signup

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"fenlow/backend/internal/configs"
)

type challengeTransport struct {
	body string
	err  error
}

func (t challengeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if t.err != nil {
		return nil, t.err
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(t.body)), Header: make(http.Header)}, nil
}

func TestChallengeValidation(t *testing.T) {
	cases := []struct {
		name, response      string
		networkError, valid bool
	}{
		{"valid", `{"success":true,"action":"web_signup","hostname":"fenlow.example"}`, false, true},
		{"expired", `{"success":false,"error-codes":["timeout-or-duplicate"]}`, false, false},
		{"wrong action", `{"success":true,"action":"web_login","hostname":"fenlow.example"}`, false, false},
		{"wrong hostname", `{"success":true,"action":"web_signup","hostname":"other.example"}`, false, false},
		{"network failure", "", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transport := challengeTransport{body: tc.response}
			if tc.networkError {
				transport.err = errors.New("unavailable")
			}
			v := Verifier{Config: configs.Turnstile{Secret: "test", Hostname: "fenlow.example"}, Client: &http.Client{Transport: transport}}
			err := v.verifyAction(context.Background(), "token", "web_signup")
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v error=%v", tc.valid, err)
			}
		})
	}
}

func TestLoginChallengeRequiresLoginAction(t *testing.T) {
	v := Verifier{
		Config: configs.Turnstile{Secret: "test", Hostname: "fenlow.example"},
		Client: &http.Client{Transport: challengeTransport{body: `{"success":true,"action":"web_signup","hostname":"fenlow.example"}`}},
	}
	if err := v.verifyAction(context.Background(), "token", "web_login"); err == nil {
		t.Fatal("signup challenge accepted for login")
	}
}

func TestChallengeFailureReasons(t *testing.T) {
	cases := []struct {
		response string
		reason   string
	}{
		{`{"success":false}`, "invalid_token"},
		{`{"success":true,"action":"web_login","hostname":"fenlow.example"}`, "action_mismatch"},
		{`{"success":true,"action":"web_signup","hostname":"other.example"}`, "hostname_mismatch"},
	}
	for _, tc := range cases {
		v := Verifier{
			Config: configs.Turnstile{Secret: "test", Hostname: "fenlow.example"},
			Client: &http.Client{Transport: challengeTransport{body: tc.response}},
		}
		err := v.verifyAction(context.Background(), "token", "web_signup")
		var failure ChallengeError
		if !errors.As(err, &failure) || failure.Reason() != tc.reason {
			t.Errorf("expected %s, got %v", tc.reason, err)
		}
	}
}
