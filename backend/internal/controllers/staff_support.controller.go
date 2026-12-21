package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/administration/queries"
)

func (c *StaffController) actor(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	principal, ok := c.principal(w, r)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(principal.ID)
	if err != nil {
		fail(w, appErrors.ErrForbidden)
		return uuid.Nil, false
	}
	return id, true
}

func (c *StaffController) StartSupport(w http.ResponseWriter, r *http.Request) {
	actor, ok := c.actor(w, r)
	if !ok {
		return
	}
	var input dtos.StaffSupportRequest
	if !decode(w, r, &input) {
		return
	}
	workspace, err := uuid.Parse(input.WorkspaceID)
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	result, err := commands.StartSupport(r.Context(), c.Service, actor, workspace, staffProof(input.Proof))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (c *StaffController) Support(w http.ResponseWriter, r *http.Request) {
	actor, ok := c.actor(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if r.Method == http.MethodDelete {
		if err := commands.EndSupport(r.Context(), c.Service, actor, id); err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusNoContent, nil)
		return
	}
	result, err := commands.ReadSupport(r.Context(), c.Service, actor, id)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}

func (c *StaffController) Health(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	result, err := queries.GetSystemHealth(r.Context(), c.Service, principal)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}
