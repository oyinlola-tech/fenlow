package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/requestmeta"
)

type challengeStub struct {
	action string
	err    error
}

func (s *challengeStub) VerifyAction(_ context.Context, token, action string) error {
	s.action = action
	if token == "" {
		return errors.New("missing")
	}
	return s.err
}

func (s *challengeStub) Record(context.Context, string) error { return nil }

func TestAuthChallengePolicy(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		source           requestmeta.Source
		status           int
		action           string
	}{
		{"web login", "/v1/auth/login", `{"turnstileToken":"token"}`, requestmeta.Web, 204, "web_login"},
		{"web signup", "/v1/auth/register", `{"turnstileToken":"token"}`, requestmeta.Web, 204, "web_signup"},
		{"missing token", "/v1/auth/login", `{}`, requestmeta.Web, 403, "web_login"},
		{"forged mobile", "/v1/auth/login", `{}`, requestmeta.Mobile, 403, ""},
		{"forged desktop", "/v1/auth/register", `{}`, requestmeta.Desktop, 403, ""},
		{"recovery", "/v1/auth/password/forgot", `{"turnstileToken":"token"}`, requestmeta.Web, 204, "web_password_recovery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &challengeStub{}
			handler := AuthChallenge(stub, configs.RequestSecurity{}, nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req = req.WithContext(requestmeta.With(req.Context(), &requestmeta.Request{Source: tc.source}))
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status || stub.action != tc.action {
				t.Fatalf("status=%d action=%s", res.Code, stub.action)
			}
		})
	}
}
