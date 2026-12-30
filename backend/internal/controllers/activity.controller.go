package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	activitycommands "fenlow/backend/internal/services/workspace_activity/commands"
	"fenlow/backend/internal/services/workspace_activity/queries"
)

func (c *WorkspaceController) Activity(w http.ResponseWriter, r *http.Request, client bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	params := r.URL.Query()
	page, err := queries.List(r.Context(), c.Store, id, middleware.UserID(r.Context()), queries.Filters{
		Cursor: params.Get("cursor"), Action: params.Get("action"), Target: params.Get("target"),
		Share: params.Get("share"), File: params.Get("file"), Client: client,
	})
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, page)
}

func (c *WorkspaceController) WorkspaceActivity(w http.ResponseWriter, r *http.Request) {
	c.Activity(w, r, false)
}

func (c *WorkspaceController) ClientAccess(w http.ResponseWriter, r *http.Request) {
	c.Activity(w, r, true)
}

func (c *WorkspaceController) ActivityExport(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if err := activitycommands.RecordExport(r.Context(), c.Store, id, middleware.UserID(r.Context())); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
