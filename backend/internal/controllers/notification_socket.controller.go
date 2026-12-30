package controllers

import (
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
)

func (c *WorkspaceController) NotificationSocket(w http.ResponseWriter, r *http.Request) {
	if c.Gateway == nil {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	c.Gateway.ServeNotifications(w, r, middleware.UserID(r.Context()))
}
