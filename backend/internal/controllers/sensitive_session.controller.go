package controllers

import (
	"errors"
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
)

func (c *AuthController) VerifySensitiveSession(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if !decode(w, r, &input) {
		return
	}
	err := c.Auth.VerifySensitiveSession(r.Context(), middleware.UserID(r.Context()), middleware.SessionToken(r), input.Password, input.Code)
	if errors.Is(err, appErrors.ErrPasskeyRequired) {
		respond(w, http.StatusForbidden, map[string]string{"error": "passkey_required"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
