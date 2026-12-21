package scanning

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestClamAVIntegration(t *testing.T) {
	socket := os.Getenv("FENLOW_CLAMD_SOCKET")
	if socket == "" {
		t.Skip("ClamAV integration socket is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	scanner := ClamAV{Socket: socket}
	infected, err := scanner.Scan(ctx, strings.NewReader("ordinary media"))
	if err != nil || infected {
		t.Fatalf("clean scan: infected=%v error=%v", infected, err)
	}
	infected, err = scanner.Scan(ctx, strings.NewReader("FENLOW-CI-ANTIVIRUS-SIGNATURE"))
	if err != nil || !infected {
		t.Fatalf("signature scan: infected=%v error=%v", infected, err)
	}
}
