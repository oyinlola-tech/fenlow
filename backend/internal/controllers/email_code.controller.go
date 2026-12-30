package controllers

import (
	"errors"
	"net/http"

	appErrors "fenlow/backend/internal/errors"
)

func (c *AuthController) VerifyEmailCode(w http.ResponseWriter, r *http.Request) {
	if c.Signup == nil {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	if err := c.Signup.CheckVerificationCooldown(r.Context(), r.RemoteAddr); err != nil {
		fail(w, err)
		return
	}
	var input struct {
		TurnstileToken string `json:"turnstileToken"`
		Email          string `json:"email"`
		Code           string `json:"code"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.VerifyEmailCode(r.Context(), input.Email, input.Code); err != nil {
		if errors.Is(err, appErrors.ErrInvalid) {
			_ = c.Signup.VerificationFailure(r.Context(), r.RemoteAddr)
			_ = c.Signup.Record(r.Context(), "email_verification_failed")
		}
		fail(w, err)
		return
	}
	c.Signup.VerificationSuccess(r.Context(), r.RemoteAddr)
	respond(w, http.StatusNoContent, nil)
}
