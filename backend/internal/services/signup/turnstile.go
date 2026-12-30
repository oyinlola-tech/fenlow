package signup

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/configs"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/requestmeta"
)

type ChallengeError struct {
	Kind string
	Err  error
}

func (e ChallengeError) Error() string  { return e.Err.Error() }
func (e ChallengeError) Unwrap() error  { return e.Err }
func (e ChallengeError) Reason() string { return e.Kind }

type Verifier struct {
	Config configs.Turnstile
	Policy configs.SignupPolicy
	Store  *repositories.Store
	Client *http.Client
	Cache  *redis.Client
}

func (v *Verifier) VerifyAction(ctx context.Context, token, action string) error {
	if token == "" || len(token) > 2048 || v.Config.Secret == "" || v.Config.Hostname == "" {
		return appErrors.ErrInvalid
	}
	if err := v.verifyAction(ctx, token, action); err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(token))
	tag, err := v.Store.Pool.Exec(ctx, "INSERT INTO signup_challenge_redemptions(token_hash, expires_at) VALUES ($1, now() + interval '5 minutes') ON CONFLICT DO NOTHING", hash[:])
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ChallengeError{Kind: "replayed", Err: appErrors.ErrInvalid}
	}
	return nil
}

func (v *Verifier) Record(ctx context.Context, outcome string) error {
	id := chimiddleware.GetReqID(ctx)
	if meta := requestmeta.From(ctx); meta != nil {
		id = meta.ID
	}
	_, err := v.Store.Pool.Exec(ctx, "INSERT INTO signup_security_events(outcome,correlation_id) VALUES ($1,$2)", outcome, id)
	return err
}

func (v *Verifier) verifyAction(ctx context.Context, token, action string) error {
	if token == "" || len(token) > 2048 || v.Config.Secret == "" || v.Config.Hostname == "" {
		return appErrors.ErrInvalid
	}
	form := url.Values{"secret": {v.Config.Secret}, "response": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return appErrors.ErrInvalid
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := v.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return appErrors.ErrUnavailable
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
		return appErrors.ErrUnavailable
	}
	var result struct {
		Success    bool     `json:"success"`
		Action     string   `json:"action"`
		Hostname   string   `json:"hostname"`
		ErrorCodes []string `json:"error-codes"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&result) != nil {
		return appErrors.ErrUnavailable
	}
	for _, code := range result.ErrorCodes {
		if code == "internal-error" {
			return appErrors.ErrUnavailable
		}
	}
	if !result.Success {
		return ChallengeError{Kind: "invalid_token", Err: appErrors.ErrInvalid}
	}
	if result.Action != action {
		return ChallengeError{Kind: "action_mismatch", Err: appErrors.ErrInvalid}
	}
	if !strings.EqualFold(result.Hostname, v.Config.Hostname) {
		return ChallengeError{Kind: "hostname_mismatch", Err: appErrors.ErrInvalid}
	}
	return nil
}
