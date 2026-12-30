package controllers

import (
	"net/http"
	"net/url"
	"time"

	"fenlow/backend/internal/services/administration/queries"
)

func (c *StaffController) RequestAudit(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	if r.Method == http.MethodPost {
		var input struct {
			From         string `json:"from"`
			Until        string `json:"until"`
			Source       string `json:"source"`
			Actor        string `json:"actor"`
			Workspace    string `json:"workspace"`
			Route        string `json:"route"`
			Status       string `json:"status"`
			Decision     string `json:"decision"`
			Version      string `json:"version"`
			ID           string `json:"id"`
			IP           string `json:"ip"`
			Installation string `json:"installation"`
		}
		if !decode(w, r, &input) {
			return
		}
		q = url.Values{"from": {input.From}, "until": {input.Until}, "source": {input.Source},
			"actor": {input.Actor}, "workspace": {input.Workspace}, "route": {input.Route},
			"status": {input.Status}, "decision": {input.Decision}, "version": {input.Version},
			"id": {input.ID}, "ip": {input.IP}, "installation": {input.Installation}}
	}
	filter := queries.RequestAuditFilter{Source: q.Get("source"), Actor: q.Get("actor"), Workspace: q.Get("workspace"),
		Route: q.Get("route"), Status: q.Get("status"), Decision: q.Get("decision"), Version: q.Get("version"), ID: q.Get("id")}
	if r.Method == http.MethodPost {
		filter.IP, filter.Installation = q.Get("ip"), q.Get("installation")
	}
	for key, dest := range map[string]**time.Time{"from": &filter.From, "until": &filter.Until} {
		if value := q.Get(key); value != "" {
			parsed, err := time.Parse(time.RFC3339, value)
			if err != nil {
				http.Error(w, "invalid date", http.StatusBadRequest)
				return
			}
			*dest = &parsed
		}
	}
	result, err := queries.RequestAudit(r.Context(), c.Service, principal, filter)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}
