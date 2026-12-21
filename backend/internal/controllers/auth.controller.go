package controllers

import (
	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/services/auth/commands"
 "fenlow/backend/internal/services/signup"
	"net/http"
 "errors"
 appErrors "fenlow/backend/internal/errors"
)

type AuthController struct {
	Notifications configs.NotificationConfig
	Auth          *commands.Auth
 Signup *signup.Verifier
	SecureCookies bool
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var input dtos.RegisterRequest
	if !decode(w, r, &input) {
		return
	}
	if c.Signup == nil {
		fail(w, appErrors.Invalid)
		return
	}
	if err := c.Signup.Record(r.Context(), "signup_attempt"); err != nil { fail(w, err); return }
	if err := c.Signup.CheckCooldown(r.Context(), r.RemoteAddr); err != nil {
		_ = c.Signup.Record(r.Context(), "signup_cooldown")
		fail(w, err)
		return
	}
	if err := signup.ValidateEmail(input.Email, c.Signup.Policy); err != nil {
		_ = c.Signup.Record(r.Context(), signup.EmailRejectionReason(err))
		fail(w, appErrors.Invalid)
		return
	}
	if err := c.Signup.Record(r.Context(), "email_valid"); err != nil { fail(w, err); return }
	if err := c.Signup.Verify(r.Context(), input.TurnstileToken); err != nil {
		if errors.Is(err, appErrors.Invalid) {
			_ = c.Signup.ChallengeFailure(r.Context(), r.RemoteAddr)
			_ = c.Signup.Record(r.Context(), "challenge_failed")
		} else {
			_ = c.Signup.Record(r.Context(), "challenge_unavailable")
		}
		fail(w, err)
		return
	}
	if err := c.Signup.Record(r.Context(), "challenge_passed"); err != nil {
		fail(w, err)
		return
	}
	if err := c.Auth.Register(r.Context(), input.Email, input.Name, input.Password); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, map[string]string{"status": "verification_required"})
}
func (c *AuthController) Verify(w http.ResponseWriter, r *http.Request) {
	if c.Signup == nil { fail(w, appErrors.Unavailable); return }
	if err := c.Signup.CheckVerificationCooldown(r.Context(), r.RemoteAddr); err != nil {
		_ = c.Signup.Record(r.Context(), "email_verification_throttled")
		if errors.Is(err, appErrors.LimitReached) {
			respond(w, http.StatusTooManyRequests, map[string]string{"error":"try_again_later"})
			return
		}
		fail(w, err)
		return
	}
	var input dtos.TokenRequest
	if !decode(w, r, &input) { return }
	if err := c.Auth.Verify(r.Context(), input.Token); err != nil {
		if errors.Is(err, appErrors.Invalid) {
			_ = c.Signup.VerificationFailure(r.Context(), r.RemoteAddr)
			_ = c.Signup.Record(r.Context(), "email_verification_failed")
		}
		fail(w, err)
		return
	}
	c.Signup.VerificationSuccess(r.Context(), r.RemoteAddr)
	respond(w, http.StatusNoContent, nil)
}
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var input dtos.LoginRequest
	if !decode(w, r, &input) {
		return
	}
	if c.Signup == nil { fail(w, appErrors.Unavailable); return }
	required, err := c.Signup.LoginChallengeRequired(r.Context(), r.RemoteAddr)
	if err != nil { fail(w, err); return }
	if required {
		_ = c.Signup.Record(r.Context(), "login_challenge_required")
		if input.TurnstileToken == "" {
			respond(w, http.StatusForbidden, map[string]string{"error":"challenge_required"})
			return
		}
		if err := c.Signup.VerifyAction(r.Context(), input.TurnstileToken, "login"); err != nil { fail(w, err); return }
	}
	device := ""
	if cookie, err := r.Cookie("fenlow_trusted_device"); err == nil { device = cookie.Value }
	token, err := c.Auth.LoginFromDevice(r.Context(), input.Email, input.Password, input.Code, device)
	if err != nil {
		if errors.Is(err, appErrors.PasskeyRequired) {
			respond(w, http.StatusForbidden, map[string]string{"error":"passkey_required"})
			return
		}
		if errors.Is(err, appErrors.MFARequired) {
			respond(w, http.StatusForbidden, map[string]string{"error":"mfa_required"})
			return
		}
		if errors.Is(err, appErrors.Unauthenticated) { _ = c.Signup.LoginFailure(r.Context(), r.RemoteAddr) }
		fail(w, err)
		return
	}
	c.Signup.LoginSuccess(r.Context(), r.RemoteAddr)
	if r.Header.Get("X-Fenlow-Client") == "mobile" {
		respond(w, http.StatusOK, map[string]string{"token": token})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Value: token, Path: "/", HttpOnly: true,
		Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: int(constants.SessionDuration.Seconds())})
	respond(w, http.StatusNoContent, nil)
}
func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	token := ""
	if cookie, err := r.Cookie("fenlow_session"); err == nil {
		token = cookie.Value
	}
	if header := r.Header.Get("Authorization"); len(header) > 7 && header[:7] == "Bearer " {
		token = header[7:]
	}
	if err := c.Auth.Logout(r.Context(), token); err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	respond(w, http.StatusNoContent, nil)
}
