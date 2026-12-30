package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"
)

func (c *WorkspaceController) ListConversations(w http.ResponseWriter, r *http.Request) {
	workspace, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	rows, err := queries.ListConversations(r.Context(), c.Store, workspace, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, rows)
}

func (c *WorkspaceController) CreateConversation(w http.ResponseWriter, r *http.Request) {
	workspace, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input struct {
		Kind         string      `json:"kind"`
		Name         string      `json:"name"`
		Participants []uuid.UUID `json:"participants"`
	}
	if !decode(w, r, &input) {
		return
	}
	row, err := commands.CreateConversation(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), input.Kind, input.Name, input.Participants)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, queries.ConversationSummary{ID: row.ID, Kind: row.Kind, Name: row.Name})
}

func (c *WorkspaceController) ChangeParticipant(w http.ResponseWriter, r *http.Request) {
	workspace, e1 := uuid.Parse(chi.URLParam(r, "id"))
	conversation, e2 := uuid.Parse(chi.URLParam(r, "conversation"))
	target, e3 := uuid.Parse(chi.URLParam(r, "member"))
	if e1 != nil || e2 != nil || e3 != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	err := commands.ChangeParticipant(r.Context(), c.Store, workspace, conversation, middleware.UserID(r.Context()), target, r.Method == http.MethodPut)
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
