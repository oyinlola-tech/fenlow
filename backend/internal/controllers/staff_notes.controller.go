package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration/commands"
)

func (c *StaffController) SupportNotes(w http.ResponseWriter, r *http.Request) {
	actor, ok := c.actor(w, r)
	if !ok {
		return
	}
	session, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if r.Method == http.MethodPost {
		var input dtos.StaffSupportNoteRequest
		if !decode(w, r, &input) {
			return
		}
		if err := commands.AddSupportNote(r.Context(), c.Service, actor, session, input.Body); err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusCreated, nil)
		return
	}
	notes, err := commands.ReadSupportNotes(r.Context(), c.Service, actor, session)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, notes)
}
