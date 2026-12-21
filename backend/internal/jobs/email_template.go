package jobs

import (
	"bytes"
	"html/template"
	"net/url"
	"strings"
)

type emailPresentation struct {
	Subject     string
	Paragraphs  []string
	ActionURL   string
	ActionLabel string
	HomeURL     string
}

var emailTemplate = template.Must(template.New("fenlow").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="margin:0;background:#f3f0eb;color:#211f1d;font-family:Arial,sans-serif">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background:#f3f0eb"><tr><td align="center" style="padding:32px 16px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;background:#ffffff;border:1px solid #ded9d2;border-radius:16px">
<tr><td style="padding:28px 32px;border-bottom:1px solid #ded9d2;font-size:25px;font-weight:700;letter-spacing:-1px;color:#211f1d"><span style="color:#e9583d">F</span> fenlow</td></tr>
<tr><td style="padding:32px">
<p style="margin:0 0 12px;color:#aa402d;font-size:11px;font-weight:700;letter-spacing:2px">FENLOW</p>
<h1 style="margin:0 0 20px;font-family:Georgia,serif;font-size:34px;line-height:1.15;font-weight:400">{{.Subject}}</h1>
{{range .Paragraphs}}<p style="margin:0 0 16px;font-size:16px;line-height:1.6;overflow-wrap:anywhere">{{.}}</p>{{end}}
{{if .ActionURL}}<p style="margin:24px 0"><a href="{{.ActionURL}}" style="display:inline-block;padding:13px 22px;background:#e9583d;color:#171310;text-decoration:none;border-radius:8px;font-weight:700">{{.ActionLabel}}</a></p>
<p style="font-size:13px;line-height:1.5;color:#625d57;overflow-wrap:anywhere">If the button does not work, open this link<br><a href="{{.ActionURL}}" style="color:#aa402d">{{.ActionURL}}</a></p>{{end}}
</td></tr>
<tr><td style="padding:22px 32px;background:#f2683f;border-top:1px solid #ded9d2;color:#211f1d;font-size:13px;line-height:1.6">
<strong style="font-size:20px;letter-spacing:-1px">fenlow</strong><br>Original media, shared simply.<br>
{{if .HomeURL}}<a href="{{.HomeURL}}/product" style="color:#211f1d">Product</a> &nbsp;·&nbsp;
<a href="{{.HomeURL}}/product/sharing" style="color:#211f1d">Sharing</a> &nbsp;·&nbsp;
<a href="{{.HomeURL}}/account-security" style="color:#211f1d">Account security</a><br>{{end}}
This is a transactional message from Fenlow. If you did not expect it, review your account security.
</td></tr></table></td></tr></table></body></html>`))

func renderEmail(message EmailMessage, webURL string) (string, error) {
	view := emailPresentation{Subject: message.Subject}
	base, err := url.Parse(strings.TrimRight(webURL, "/"))
	if err == nil && (base.Scheme == "https" || base.Scheme == "http" && base.Hostname() == "localhost") && base.Host != "" {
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
		if line = strings.TrimSpace(line); line != "" {
			view.Paragraphs = append(view.Paragraphs, line)
		}
	}
	var result bytes.Buffer
	err = emailTemplate.Execute(&result, view)
	return result.String(), err
}
