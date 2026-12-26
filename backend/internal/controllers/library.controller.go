package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/library/commands"
	"fenlow/backend/internal/services/library/queries"
)

func libraryScope(w http.ResponseWriter, r *http.Request) (uuid.UUID, enums.LibraryKind, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	kind := enums.LibraryKind(chi.URLParam(r, "kind"))
	if err != nil || !kind.Valid() {
		fail(w, appErrors.ErrInvalid)
		return uuid.Nil, "", false
	}
	return id, kind, true
}

func (c *WorkspaceController) ListContainers(w http.ResponseWriter, r *http.Request) {
	id, kind, ok := libraryScope(w, r)
	if !ok {
		return
	}
	rows, err := queries.ListContainers(r.Context(), c.Store, id, middleware.UserID(r.Context()), kind)
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]dtos.LibraryContainer, 0, len(rows))
	for _, row := range rows {
		result = append(result, dtos.ContainerFrom(row))
	}
	respond(w, http.StatusOK, result)
}

func (c *WorkspaceController) CreateContainer(w http.ResponseWriter, r *http.Request) {
	id, kind, ok := libraryScope(w, r)
	if !ok {
		return
	}
	var input dtos.ContainerRequest
	if !decode(w, r, &input) {
		return
	}
	row, err := commands.CreateContainer(r.Context(), c.Store, id, middleware.UserID(r.Context()), kind, input.Name)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, dtos.ContainerFrom(row))
}

func (c *WorkspaceController) ManageContainer(w http.ResponseWriter, r *http.Request) {
	id, kind, ok := libraryScope(w, r)
	if !ok {
		return
	}
	containerID, err := uuid.Parse(chi.URLParam(r, "container"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	actor := middleware.UserID(r.Context())
	if r.Method == http.MethodDelete {
		if err := commands.DeleteContainer(r.Context(), c.Store, id, actor, containerID, kind); err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusNoContent, nil)
		return
	}
	var input dtos.ContainerRequest
	if !decode(w, r, &input) {
		return
	}
	row, err := commands.RenameContainer(r.Context(), c.Store, id, actor, containerID, kind, input.Name)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, dtos.ContainerFrom(row))
}

func (c *WorkspaceController) ContainerFiles(w http.ResponseWriter, r *http.Request) {
	workspace, kind, ok := libraryScope(w, r)
	if !ok {
		return
	}
	container, err := uuid.Parse(chi.URLParam(r, "container"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	actor := middleware.UserID(r.Context())
	if r.Method == http.MethodGet {
		files, err := queries.ContainerFiles(r.Context(), c.Store, workspace, actor, container, kind)
		if err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusOK, files)
		return
	}
	file, err := uuid.Parse(chi.URLParam(r, "file"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if err := commands.SetContainerFile(r.Context(), c.Store, workspace, actor, container, file, kind, r.Method == http.MethodPut); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
