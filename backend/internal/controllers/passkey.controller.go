package controllers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/auth/commands"
)

type passkeyFinish struct {
	Challenge string `json:"challenge"`
	Credential json.RawMessage `json:"credential"`
}

func (input passkeyFinish) request(r *http.Request) *http.Request {
	copy := r.Clone(r.Context())
	copy.Body = io.NopCloser(bytes.NewReader(input.Credential))
	return copy
}

func (c *AuthController) BeginPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	var input struct { Password string `json:"password"`; Code string `json:"code"` }
	if !decode(w, r, &input) { return }
	options, challenge, err := c.Auth.BeginPasskeyRegistration(r.Context(), middleware.UserID(r.Context()), input.Password, input.Code)
	if err != nil { fail(w, err); return }
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]any{"options": options, "challenge": challenge})
}

func (c *AuthController) FinishPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	var input passkeyFinish
	if !decode(w, r, &input) { return }
	if err := c.Auth.FinishPasskeyRegistration(r.Context(), middleware.UserID(r.Context()), input.Challenge, input.request(r)); err != nil { fail(w, err); return }
	clearCustomerCookie(w, c.SecureCookies)
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) BeginPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	var input struct { Email string `json:"email"`; Password string `json:"password"`; Code string `json:"code"` }
	if !decode(w, r, &input) { return }
	options, challenge, err := c.Auth.BeginPasskeyLogin(r.Context(), input.Email, input.Password, input.Code)
	if err != nil { fail(w, err); return }
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]any{"options": options, "challenge": challenge})
}

func (c *AuthController) FinishPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	var input passkeyFinish
	if !decode(w, r, &input) { return }
	token, device, err := c.Auth.FinishPasskeyLogin(r.Context(), input.Challenge, input.request(r))
	if err != nil { fail(w, err); return }
	http.SetCookie(w, &http.Cookie{Name: "fenlow_trusted_device", Value: device, Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: int(commands.TrustedDeviceDuration.Seconds())})
	if r.Header.Get("X-Fenlow-Client") == "mobile" {
		respond(w, http.StatusOK, map[string]string{"token": token})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Value: token, Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: int(constants.SessionDuration.Seconds())})
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) BeginPasskeyRemoval(w http.ResponseWriter, r *http.Request) {
	options, challenge, err := c.Auth.BeginPasskeyRemoval(r.Context(), middleware.UserID(r.Context()))
	if err != nil { fail(w, err); return }
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]any{"options": options, "challenge": challenge})
}

func (c *AuthController) FinishPasskeyRemoval(w http.ResponseWriter, r *http.Request) {
	var input passkeyFinish
	if !decode(w, r, &input) { return }
	if err := c.Auth.FinishPasskeyRemoval(r.Context(), middleware.UserID(r.Context()), input.Challenge, input.request(r)); err != nil { fail(w, err); return }
	clearCustomerCookie(w, c.SecureCookies)
	respond(w, http.StatusNoContent, nil)
}

func clearCustomerCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (c *AuthController) BeginPasskeyStepUp(w http.ResponseWriter, r *http.Request) {
	options, challenge, err := c.Auth.BeginPasskeyStepUp(r.Context(), middleware.UserID(r.Context()))
	if err != nil { fail(w, err); return }
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]any{"options": options, "challenge": challenge})
}

func (c *AuthController) FinishPasskeyStepUp(w http.ResponseWriter, r *http.Request) {
	var input passkeyFinish
	if !decode(w, r, &input) { return }
	proof, err := c.Auth.FinishPasskeyStepUp(r.Context(), middleware.UserID(r.Context()), input.Challenge, middleware.SessionToken(r), input.request(r))
	if err != nil { fail(w, err); return }
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]string{"proof": proof})
}
