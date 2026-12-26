package controllers

import (
	"net/http"

	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/administration/queries"
)

func (c *StaffController) BillingPrices(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		prices, err := queries.BillingPrices(r.Context(), c.Service, principal)
		if err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusOK, prices)
		return
	}
	actor, err := uuid.Parse(principal.ID)
	if err != nil {
		fail(w, appErrors.ErrForbidden)
		return
	}
	var input struct {
		Currency string         `json:"currency"`
		Rate     int64          `json:"rateMinorPerGb"`
		Proof    commands.Proof `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := commands.SetBillingPrice(r.Context(), c.Service, actor, input.Currency, input.Rate, input.Proof); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
