package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaffOriginsDoNotAuthorizeCustomerRequests(t *testing.T) {
	handler := Origin("https://web.example", "tauri://localhost")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	cases := []struct {
		path   string
		origin string
		status int
	}{
		{"/v1/admin/overview", "tauri://localhost", http.StatusNoContent},
		{"/v1/workspaces", "tauri://localhost", http.StatusForbidden},
		{"/v1/admin/overview", "https://untrusted.example", http.StatusForbidden},
		{"/v1/workspaces", "https://web.example", http.StatusNoContent},
	}
	for _, test := range cases {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		request.Header.Set("Origin", test.origin)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s %s: got %d, want %d", test.path, test.origin, response.Code, test.status)
		}
	}
}
