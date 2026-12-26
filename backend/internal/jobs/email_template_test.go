package jobs

import (
	"strings"
	"testing"
)

func TestEmailPresentationEscapesAndScopesLinks(t *testing.T) {
	message := EmailMessage{
		Subject: "<script>alert(1)</script>",
		Body:    "Verify your email.\nhttps://fenlow.example/verify-email?token=abc",
	}
	html, err := renderEmail(message, "https://fenlow.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Verify email", "fenlow.example/verify-email", "&lt;script&gt;", "Account security"} {
		if !strings.Contains(html, expected) {
			t.Fatalf("missing %s", expected)
		}
	}
	if strings.Contains(html, "<script>") {
		t.Fatal("unescaped subject")
	}
	message.Body = "https://untrusted.example/verify-email"
	html, err = renderEmail(message, "https://fenlow.example")
	if err != nil || strings.Contains(html, `href="https://untrusted.example`) {
		t.Fatal("untrusted action link")
	}
}
