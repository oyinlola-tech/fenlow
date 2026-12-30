package controllers

import (
	"net/http"

	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/uploads/commands"
)

func (c *WorkspaceController) AbortUpload(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	if err := commands.AbortUpload(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
