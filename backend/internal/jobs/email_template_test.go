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

func TestEmailPresentationShowsCodeAndCategory(t *testing.T) {
	html, err := renderEmail(EmailMessage{
		Subject: "Verify your Fenlow email",
		Body:    "Verification code: 123456\nVerify your email: https://fenlow.example/verify-email?token=abc",
	}, "https://fenlow.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"ACCOUNT SECURITY", "123456", "Verification code", "Verify email", "/account-security"} {
		if !strings.Contains(html, expected) {
			t.Fatalf("missing %s", expected)
		}
	}
}

func TestEmailPresentationOmitsUnsafeHomeAndClassifiesMessages(t *testing.T) {
	html, err := renderEmail(EmailMessage{
		Subject: "You have unread Fenlow messages",
		Body:    "Open https://fenlow.example/workspace",
	}, "https://user@fenlow.example")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "MESSAGES") || strings.Contains(html, "user@fenlow.example") {
		t.Fatal("unexpected email presentation")
	}
}

func TestEmailPresentationIncludesSpamGuidanceForVerification(t *testing.T) {
	html, err := renderEmail(EmailMessage{
		Subject: "Verify your Fenlow email",
		Body:    "Verification code: 123456",
	}, "https://fenlow.example")
	if err != nil || !strings.Contains(html, "spam or junk folder") {
		t.Fatal("missing verification delivery guidance")
	}
	if emailCategory("Fenlow passkey added") != "ACCOUNT SECURITY" {
		t.Fatal("incorrect passkey category")
	}
}
