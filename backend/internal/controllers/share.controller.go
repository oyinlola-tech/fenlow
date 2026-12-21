package controllers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/sharing/commands"
	"fenlow/backend/internal/services/sharing/queries"
)

type SharePassword struct {
	Password string `json:"password"`
}

func (c *WorkspaceController) CreateShare(w http.ResponseWriter, r *http.Request) {
	id, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	var input commands.ShareInput
	if !decode(w, r, &input) {
		return
	}
	share, err := commands.CreateShare(r.Context(), c.Store, id, middleware.UserID(r.Context()), input)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, share)
}

func (c *WorkspaceController) RevokeShare(w http.ResponseWriter, r *http.Request) {
	workspace, id, ok := uploadScope(w, r, true)
	if !ok {
		return
	}
	if err := commands.RevokeShare(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), id); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *WorkspaceController) SharedFiles(w http.ResponseWriter, r *http.Request) {
	var input SharePassword
	if !decode(w, r, &input) {
		return
	}
	token := chi.URLParam(r, "token")
	rows, err := queries.SharedFiles(r.Context(), c.Store, token, input.Password)
	if err != nil {
		action := "access.denied"
		if errors.Is(err, appErrors.ErrUnauthenticated) {
			action = "password.rejected"
		}
		if !c.recordAccess(w, r, token, action, "failure", uuid.Nil) {
			return
		}
		fail(w, err)
		return
	}
	if !c.recordAccess(w, r, token, "gallery.opened", "success", uuid.Nil) {
		return
	}
	files := make([]dtos.MediaFile, 0, len(rows))
	for _, row := range rows {
		files = append(files, dtos.MediaFrom(row))
	}
	respond(w, http.StatusOK, files)
}

func (c *WorkspaceController) SharedDownload(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "file"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input SharePassword
	if !decode(w, r, &input) {
		return
	}
	token := chi.URLParam(r, "token")
	url, err := queries.SharedDownload(r.Context(), c.Store, c.Storage, token, input.Password, id)
	if err != nil {
		if !c.recordAccess(w, r, token, "download.denied", "failure", uuid.Nil) {
			return
		}
		fail(w, err)
		return
	}
	if !c.recordAccess(w, r, token, "download.authorized", "success", id) {
		return
	}
	respond(w, http.StatusOK, dtos.DownloadURL{URL: url})
}

func (c *WorkspaceController) ListShares(w http.ResponseWriter, r *http.Request) {
	id, _, ok := uploadScope(w, r, false)
	if !ok {
		return
	}
	shares, err := queries.ListShares(r.Context(), c.Store, id, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, shares)
}
