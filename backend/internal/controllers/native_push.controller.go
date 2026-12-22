package controllers

import (
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/requestmeta"
)

func (c *AuthController) SaveNativePush(w http.ResponseWriter, r *http.Request) {
	meta := requestmeta.From(r.Context())
	if c.Notifications.FCMProject == "" || meta == nil || meta.Source != requestmeta.Mobile {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	var input struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := repositories.SaveNativePush(r.Context(), c.Auth.Store, middleware.UserID(r.Context()), input.Platform, input.Token); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) DeleteNativePush(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := repositories.DeleteNativePush(r.Context(), c.Auth.Store, middleware.UserID(r.Context()), input.Token); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
