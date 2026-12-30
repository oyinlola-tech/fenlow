package controllers

import "net/http"

func (c *AuthController) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email          string `json:"email"`
		TurnstileToken string `json:"turnstileToken"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.RequestPasswordReset(r.Context(), input.Email); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (c *AuthController) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		TurnstileToken string `json:"turnstileToken"`
		Token          string `json:"token"`
		Password       string `json:"password"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.ResetPassword(r.Context(), input.Token, input.Password); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email          string `json:"email"`
		TurnstileToken string `json:"turnstileToken"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.ResendVerification(r.Context(), input.Email); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}
