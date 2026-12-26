package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/configs"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/requestmeta"
)

type ChallengeVerifier interface {
	VerifyAction(context.Context, string, string) error
	Record(context.Context, string) error
}

var authActions = map[string]string{
	"/v1/auth/register":             "web_signup",
	"/v1/auth/login":                "web_login",
	"/v1/auth/password/forgot":      "web_password_recovery",
	"/v1/auth/password/reset":       "web_password_recovery",
	"/v1/auth/verify":               "web_email_verification",
	"/v1/auth/verify-code":          "web_email_verification",
	"/v1/auth/verification/resend":  "web_resend_verification",
	"/v1/auth/passkey/login/finish": "passkey_continuation",
}

func AuthChallenge(verifier ChallengeVerifier, config configs.RequestSecurity, cache *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			action, protected := authActions[r.URL.Path]
			if !protected || r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}
			meta := requestmeta.From(r.Context())
			if meta == nil || verifier == nil {
				http.Error(w, "security unavailable", http.StatusServiceUnavailable)
				return
			}
			meta.Action = action
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
			if err != nil {
				meta.Decision = "invalid_body"
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			switch meta.Source {
			case requestmeta.Web:
				if action == "passkey_continuation" {
					next.ServeHTTP(w, r)
					return
				}
				var input struct {
					Token string `json:"turnstileToken"`
				}
				if json.Unmarshal(body, &input) != nil {
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}
				err = verifier.VerifyAction(r.Context(), input.Token, action)
				if err != nil {
					meta.Challenge, meta.Decision = "failed", "challenge_denied"
					meta.ChallengeReason = "invalid_token"
					var reason interface{ Reason() string }
					if errors.As(err, &reason) {
						meta.ChallengeReason = reason.Reason()
					}
					meta.HostnameValidation = "not_checked"
					if meta.ChallengeReason == "hostname_mismatch" {
						meta.HostnameValidation = "failed"
					}
					_ = verifier.Record(r.Context(), "challenge_failed")
					status := http.StatusForbidden
					if errors.Is(err, appErrors.ErrUnavailable) {
						status = http.StatusServiceUnavailable
						meta.Challenge = "unavailable"
						meta.ChallengeReason = "verification_unavailable"
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(status)
					_, _ = w.Write([]byte(`{"error":"challenge_required"}`))
					return
				}
				meta.Challenge, meta.Decision = "passed", "web_challenge"
				meta.HostnameValidation = "passed"
			case requestmeta.Mobile, requestmeta.Desktop:
				meta.Action = "native_attestation"
				if meta.Source == requestmeta.Mobile && r.Header.Get("X-Fenlow-IOS-Assertion") != "" {
					meta.Action = "ios_app_attest"
					if config.IOS == nil || config.IOS.Verify(r.Context(),
						r.Header.Get("X-Fenlow-IOS-Challenge"), r.Header.Get("X-Fenlow-IOS-Key-ID"),
						r.Header.Get("X-Fenlow-IOS-Assertion"), r.Method, r.URL.Path, body) != nil {
						meta.Challenge, meta.Decision = "failed", "native_integrity_denied"
						http.Error(w, "native integrity required", http.StatusForbidden)
						return
					}
					meta.Challenge, meta.Decision = "passed", "ios_app_attest"
					next.ServeHTTP(w, r)
					return
				}
				if meta.Source == requestmeta.Mobile && r.Header.Get("X-Fenlow-Play-Integrity") != "" {
					meta.Action = "android_integrity"
					nonce := r.Header.Get("X-Fenlow-Integrity-Nonce")
					if cache == nil || config.AndroidIntegrity == nil ||
						config.AndroidIntegrity.Verify(r.Context(), r.Header.Get("X-Fenlow-Play-Integrity"), nonce, r.Method, r.URL.Path, body, time.Now()) != nil {
						meta.Challenge, meta.Decision = "failed", "native_integrity_denied"
						http.Error(w, "native integrity required", http.StatusForbidden)
						return
					}
					hash := sha256.Sum256([]byte(nonce))
					ok, err := cache.SetNX(r.Context(), "fenlow:android-integrity:"+hex.EncodeToString(hash[:]), "1", 3*time.Minute).Result()
					if err != nil || !ok {
						meta.Challenge, meta.Decision = "failed", "native_attestation_replay"
						http.Error(w, "native integrity unavailable", http.StatusForbidden)
						return
					}
					meta.Challenge, meta.Decision = "passed", "android_integrity"
					next.ServeHTTP(w, r)
					return
				}
				claims, verifyErr := requestmeta.VerifyAttestation(r.Header.Get("X-Fenlow-Attestation"),
					config.AttestationKey, config.AttestationIssuer, meta.Source, r.Method, r.URL.Path, body, time.Now())
				if verifyErr != nil || cache == nil {
					meta.Challenge, meta.Decision = "failed", "native_attestation_required"
					http.Error(w, "native attestation required", http.StatusForbidden)
					return
				}
				ttl := time.Until(time.Unix(claims.Expires, 0))
				if ttl <= 0 {
					http.Error(w, "native attestation expired", http.StatusForbidden)
					return
				}
				hash := sha256.Sum256([]byte(claims.Issuer + ":" + claims.ID))
				ok, cacheErr := cache.SetNX(r.Context(), "fenlow:attestation:"+hex.EncodeToString(hash[:]), "1",
					ttl).Result()
				if cacheErr != nil || !ok {
					meta.Challenge, meta.Decision = "failed", "native_attestation_replay"
					http.Error(w, "native attestation unavailable", http.StatusForbidden)
					return
				}
				meta.Challenge, meta.Decision = "passed", "native_attestation"
			default:
				meta.Decision = "source_denied"
				http.Error(w, "source not permitted", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
