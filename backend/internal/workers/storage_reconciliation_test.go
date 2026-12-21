package workers

import (
	"errors"
	"net/http"
	"testing"

	"fenlow/backend/internal/storage/providers/s3"
)

func TestObjectReconciliationOutcome(t *testing.T) {
	cases := []struct {
		name string
		size int64
		err  error
		want string
	}{
		{"matching", 42, nil, "matched"},
		{"different size", 41, nil, "size_mismatch"},
		{"missing", 0, s3.StatusError(http.StatusNotFound), "missing"},
		{"access denied", 0, s3.StatusError(http.StatusForbidden), "unavailable"},
		{"network error", 0, errors.New("network unavailable"), "unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := objectReconciliationOutcome(tc.size, 42, tc.err); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
