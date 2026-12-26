package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/requestmeta"
)

func TestSourceBoundaries(t *testing.T) {
	for _, tc := range []struct {
		source  requestmeta.Source
		path    string
		allowed bool
	}{
		{requestmeta.Web, "/v1/auth/login", true},
		{requestmeta.Web, "/v1/admin/requests", false},
		{requestmeta.AdminDesktop, "/v1/admin/requests", true},
		{requestmeta.AdminDesktop, "/v1/auth/login", false},
		{requestmeta.PublicClient, "/v1/shares/token/access", true},
		{requestmeta.PublicClient, "/v1/workspaces", false},
		{requestmeta.InternalService, "/v1/workspaces", false},
		{"unknown", "/v1/workspaces", false},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		allowed := tc.source.Valid() && sourceAllowed(tc.source, tc.path, req, configs.RequestSecurity{})
		if allowed != tc.allowed {
			t.Errorf("%s %s allowed=%v", tc.source, tc.path, allowed)
		}
	}
}
