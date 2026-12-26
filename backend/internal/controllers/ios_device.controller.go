package controllers

import (
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/integrity"
	"fenlow/backend/internal/requestmeta"
)

type IOSDeviceController struct {
	Service *integrity.IOS
}

func (c *IOSDeviceController) allowed(w http.ResponseWriter, r *http.Request) bool {
	meta := requestmeta.From(r.Context())
	if c.Service == nil {
		fail(w, appErrors.ErrUnavailable)
		return false
	}
	if meta == nil || meta.Source != requestmeta.Mobile {
		fail(w, appErrors.ErrForbidden)
		return false
	}
	return true
}

func (c *IOSDeviceController) Challenge(w http.ResponseWriter, r *http.Request) {
	if !c.allowed(w, r) {
		return
	}
	var input struct {
		Purpose string `json:"purpose"`
	}
	if !decode(w, r, &input) {
		return
	}
	challenge, err := c.Service.Issue(r.Context(), input.Purpose)
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	respond(w, http.StatusOK, map[string]string{"challenge": challenge})
}

func (c *IOSDeviceController) Enroll(w http.ResponseWriter, r *http.Request) {
	if !c.allowed(w, r) {
		return
	}
	var input struct {
		Challenge   string `json:"challenge"`
		KeyID       string `json:"keyId"`
		Attestation string `json:"attestation"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Service.Enroll(r.Context(), input.Challenge, input.KeyID, input.Attestation); err != nil {
		fail(w, appErrors.ErrForbidden)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
