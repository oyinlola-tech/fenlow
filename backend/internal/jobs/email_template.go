package jobs

import (
	"bytes"
	"html/template"
	"net/url"
	"strings"
)

type emailPresentation struct {
	Subject     string
	Category    string
	Paragraphs  []string
	Code        string
	ActionURL   string
	ActionLabel string
	HomeURL     string
}

var emailTemplate = template.Must(template.New("fenlow").Parse(emailMarkup))

func renderEmail(message EmailMessage, webURL string) (string, error) {
	view := emailPresentation{Subject: message.Subject, Category: emailCategory(message.Subject)}
	base, err := url.Parse(strings.TrimRight(webURL, "/"))
	if err == nil && (base.Scheme == "https" || base.Scheme == "http" && base.Hostname() == "localhost") && base.Host != "" && base.User == nil && base.RawQuery == "" && base.Fragment == "" {
		view.HomeURL = base.String()
	}
	body := message.Body
	for _, word := range strings.Fields(body) {
		link, err := url.Parse(word)
		if err != nil || view.HomeURL == "" || link.Scheme != base.Scheme || link.Host != base.Host || link.User != nil {
			continue
		}
		view.ActionURL = word
		view.ActionLabel = "Open Fenlow"
		switch {
		case strings.Contains(link.Path, "verify-email"):
			view.ActionLabel = "Verify email"
		case strings.Contains(link.Path, "reset-password"):
			view.ActionLabel = "Reset password"
		case strings.Contains(link.Path, "accept-invitation"):
			view.ActionLabel = "Accept invitation"
		}
		body = strings.Replace(body, word, "", 1)
		break
	}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if view.ActionURL != "" && (line == "Verify your email:" || line == "Reset your password:") {
			continue
		}
		if code, ok := strings.CutPrefix(line, "Verification code: "); ok && isVerificationCode(code) {
			view.Code = code
		} else if line != "" {
			view.Paragraphs = append(view.Paragraphs, line)
		}
	}
	if view.Code != "" || view.ActionLabel == "Reset password" || view.ActionLabel == "Verify email" {
		view.Paragraphs = append(view.Paragraphs, "If you request another email and it does not appear in your inbox, check your spam or junk folder.")
	}
	var result bytes.Buffer
	err = emailTemplate.Execute(&result, view)
	return result.String(), err
}

func isVerificationCode(value string) bool {
	if len(value) != 6 {
		return false
	}
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func emailCategory(subject string) string {
	value := strings.ToLower(subject)
	switch {
	case strings.Contains(value, "message"):
		return "MESSAGES"
	case strings.Contains(value, "invitation"):
		return "INVITATIONS"
	case strings.Contains(value, "security"), strings.Contains(value, "password"), strings.Contains(value, "verify"), strings.Contains(value, "authenticator"), strings.Contains(value, "passkey"):
		return "ACCOUNT SECURITY"
	default:
		return "WORKSPACE"
	}
}
