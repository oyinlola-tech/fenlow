package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/uploads/commands"
	"fenlow/backend/internal/services/uploads/queries"
)

func uploadScope(w http.ResponseWriter, r *http.Request, includeFile bool) (uuid.UUID, uuid.UUID, bool) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return uuid.Nil, uuid.Nil, false
	}
	if !includeFile {
		return workspaceID, uuid.Nil, true
	}
	id, err := uuid.Parse(chi.URLParam(r, "file"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return uuid.Nil, uuid.Nil, false
	}
	return workspaceID, id, true
}

func (c *WorkspaceController) StartUpload(w http.ResponseWriter, r *http.Request) {
	workspace, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	var input commands.UploadInput
	if !decode(w, r, &input) {
		return
	}
	plan, err := commands.StartUpload(r.Context(), c.Store, c.Storage, workspace, middleware.UserID(r.Context()), input)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, plan)
}

func (c *WorkspaceController) ResumeUpload(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	plan, err := commands.ResumeUpload(r.Context(), c.Store, c.Storage, workspace, middleware.UserID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, plan)
}

func (c *WorkspaceController) CompleteUpload(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	err := commands.CompleteUpload(r.Context(), c.Store, c.Storage, c.Verifications, workspace, middleware.UserID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, nil)
}

func (c *WorkspaceController) ListMedia(w http.ResponseWriter, r *http.Request) {
	workspace, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	before := uuid.Nil
	if value := r.URL.Query().Get("before"); value != "" {
		var err error
		before, err = uuid.Parse(value)
		if err != nil || before == uuid.Nil {
			fail(w, appErrors.ErrInvalid)
			return
		}
	}
	rows, err := queries.ListMedia(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), before)
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]dtos.MediaFile, 0, len(rows))
	for _, row := range rows {
		result = append(result, dtos.MediaFrom(row))
	}
	respond(w, http.StatusOK, result)
}

func (c *WorkspaceController) DownloadMedia(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	url, err := queries.DownloadURL(r.Context(), c.Store, c.Storage, workspace, middleware.UserID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, dtos.DownloadURL{URL: url})
}
