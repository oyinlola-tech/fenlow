package controllers

import (
	"net/http"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/media/queries"

	"github.com/go-chi/chi/v5"
)

func (c *WorkspaceController) PreviewMedia(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	url, err := queries.PreviewURL(r.Context(), c.Store, c.Storage, workspace, middleware.UserID(r.Context()), id, chi.URLParam(r, "kind"))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, dtos.DownloadURL{URL: url})
}
