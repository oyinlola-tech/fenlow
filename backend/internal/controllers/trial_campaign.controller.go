package controllers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/administration/queries"
)

func (c *StaffController) TrialCampaigns(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		data, err := queries.TrialCampaigns(r.Context(), c.Service, principal)
		if err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusOK, data)
		return
	}
	actor, err := uuid.Parse(principal.ID)
	if err != nil {
		fail(w, appErrors.ErrForbidden)
		return
	}
	var input struct {
		Start time.Time      `json:"start"`
		End   time.Time      `json:"end"`
		Max   int            `json:"max"`
		Proof commands.Proof `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	target := chi.URLParam(r, "id")
	switch chi.URLParam(r, "action") {
	case "":
		err = commands.CreateTrialCampaign(r.Context(), c.Service, actor, input.Start, input.End, input.Max, input.Proof)
	case "close", "disqualify":
		id, parseErr := uuid.Parse(target)
		if parseErr != nil {
			fail(w, appErrors.ErrInvalid)
			return
		}
		if chi.URLParam(r, "action") == "close" {
			err = commands.CloseTrialCampaign(r.Context(), c.Service, actor, id, input.Proof)
		} else {
			err = commands.DisqualifyTrial(r.Context(), c.Service, actor, id, input.Proof)
		}
	default:
		err = appErrors.ErrInvalid
	}
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *StaffController) ReviewSignup(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	actor, err := uuid.Parse(principal.ID)
	if err != nil {
		fail(w, appErrors.ErrForbidden)
		return
	}
	user, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input struct {
		Excluded *bool          `json:"excluded"`
		Proof    commands.Proof `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Excluded == nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if err := commands.ReviewSignup(r.Context(), c.Service, actor, user, *input.Excluded, input.Proof); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
