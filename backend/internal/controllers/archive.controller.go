package controllers

import (
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/media/commands"
	"fenlow/backend/internal/services/media/queries"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (c *WorkspaceController) CreateArchive(w http.ResponseWriter, r *http.Request) {
	workspace, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	var input struct {
		FileIDs []uuid.UUID `json:"fileIds"`
	}
	if !decode(w, r, &input) {
		return
	}
	id, err := commands.CreateArchive(r.Context(), c.Store, c.Storage, c.Archives, workspace, middleware.UserID(r.Context()), input.FileIDs)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, map[string]uuid.UUID{"id": id})
}

func (c *WorkspaceController) ArchiveStatus(w http.ResponseWriter, r *http.Request) {
	workspace, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "archive"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	result, err := queries.GetArchive(r.Context(), c.Store, c.Storage, workspace, middleware.UserID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, result)
}
