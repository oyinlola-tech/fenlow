package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	sharing "fenlow/backend/internal/services/sharing/commands"
	"fenlow/backend/internal/services/sharing/queries"
	uploads "fenlow/backend/internal/services/uploads/commands"
)

func (c *WorkspaceController) CreateUploadRequest(w http.ResponseWriter, r *http.Request) {
	id, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	var input sharing.UploadRequestInput
	if !decode(w, r, &input) {
		return
	}
	result, err := sharing.CreateUploadRequest(r.Context(), c.Store, id, middleware.UserID(r.Context()), input)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (c *WorkspaceController) RevokeUploadRequest(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	if err := sharing.RevokeUploadRequest(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), id); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *WorkspaceController) StartGuestUpload(w http.ResponseWriter, r *http.Request) {
	var input uploads.UploadInput
	if !decode(w, r, &input) {
		return
	}
	plan, err := uploads.StartGuestUpload(r.Context(), c.Store, c.Storage, chi.URLParam(r, "token"), input)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, plan)
}

func guestUploadID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "file"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return uuid.Nil, false
	}
	return id, true
}

func (c *WorkspaceController) ResumeGuestUpload(w http.ResponseWriter, r *http.Request) {
	id, ok := guestUploadID(w, r)
	if !ok {
		return
	}
	plan, err := uploads.ResumeGuestUpload(r.Context(), c.Store, c.Storage, chi.URLParam(r, "token"), id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, plan)
}

func (c *WorkspaceController) CompleteGuestUpload(w http.ResponseWriter, r *http.Request) {
	id, ok := guestUploadID(w, r)
	if !ok {
		return
	}
	err := uploads.CompleteGuestUpload(r.Context(), c.Store, c.Storage, c.Verifications, chi.URLParam(r, "token"), id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, nil)
}

func (c *WorkspaceController) ListUploadRequests(w http.ResponseWriter, r *http.Request) {
	id, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	rows, err := queries.ListUploadRequests(r.Context(), c.Store, id, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, rows)
}
