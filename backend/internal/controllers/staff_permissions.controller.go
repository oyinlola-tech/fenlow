package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration/commands"
)

func (c *StaffController) Permissions(w http.ResponseWriter, r *http.Request) {
	actor, ok := c.actor(w, r)
	if !ok {
		return
	}
	target, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input dtos.StaffPermissionsRequest
	if !decode(w, r, &input) {
		return
	}
	if err := commands.SetPermissions(r.Context(), c.Service, actor, target, input.Permissions, staffProof(input.Proof)); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
