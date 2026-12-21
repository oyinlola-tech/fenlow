package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"
)

func (c *WorkspaceController) ListMessages(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	rows, err := queries.ListMessages(r.Context(), c.Store, id, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]dtos.Message, 0, len(rows))
	for _, row := range rows {
		result = append(result, dtos.MessageFrom(row))
	}
	if err := queries.AttachMessageDetails(r.Context(), c.Store, id, id, result); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}

func (c *WorkspaceController) SendMessage(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input dtos.MessageRequest
	if !decode(w, r, &input) {
		return
	}
	row, err := commands.SendMessage(r.Context(), c.Store, id, middleware.UserID(r.Context()), input.ClientID, input.Body)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, dtos.MessageFrom(row))
}
