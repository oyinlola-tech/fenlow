package controllers

import (
	"net/http"

	webpush "github.com/SherClockHolmes/webpush-go"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/repositories"
)

func (c *AuthController) NotificationPreferences(w http.ResponseWriter, r *http.Request) {
	email, push, err := repositories.NotificationPreferences(r.Context(), c.Auth.Store, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]any{"email": email, "push": push, "publicKey": c.Notifications.PublicKey})
}

func (c *AuthController) UpdateNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email bool `json:"email"`
		Push  bool `json:"push"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := repositories.SetNotificationPreferences(r.Context(), c.Auth.Store, middleware.UserID(r.Context()), input.Email, input.Push); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) SavePushSubscription(w http.ResponseWriter, r *http.Request) {
	if c.Notifications.PublicKey == "" {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	var input webpush.Subscription
	if !decode(w, r, &input) {
		return
	}
	if err := repositories.SavePushSubscription(r.Context(), c.Auth.Store, middleware.UserID(r.Context()), input); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) DeletePushSubscription(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Endpoint string `json:"endpoint"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := repositories.DeletePushSubscription(r.Context(), c.Auth.Store, middleware.UserID(r.Context()), input.Endpoint); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
