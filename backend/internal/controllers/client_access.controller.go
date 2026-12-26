package controllers

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/services/client_access/commands"
)

func (c *WorkspaceController) recordAccess(w http.ResponseWriter, r *http.Request, token, action, outcome string, file uuid.UUID) bool {
	var session uuid.UUID
	if cookie, err := r.Cookie("fenlow_access"); err == nil {
		session, _ = uuid.Parse(cookie.Value)
	}
	id, err := commands.RecordAccess(r.Context(), c.Store, commands.AccessInput{
		Token: token, SessionID: session, FileID: file, Action: action, Outcome: outcome,
		Device: commands.DeviceType(r.UserAgent()),
	})
	if err != nil {
		fail(w, err)
		return false
	}
	if id != uuid.Nil && outcome == "success" {
		http.SetCookie(w, &http.Cookie{Name: "fenlow_access", Value: id.String(), Path: "/v1/shares/",
			HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: int((24 * time.Hour).Seconds())})
	}
	return true
}
