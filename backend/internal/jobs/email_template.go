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
<body style="margin:0;padding:0;background:#f3f0eb;color:#211f1d;font-family:Arial,sans-serif">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background:#f3f0eb"><tr><td align="center" style="padding:24px 12px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;background:#ffffff;border:1px solid #ded9d2;border-radius:14px">
<tr><td style="padding:18px 24px;border-bottom:1px solid #ded9d2">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr>
<td style="font-size:26px;font-weight:700;letter-spacing:-1.5px;color:#211f1d">fenlow<span style="color:#e9583d">.</span></td>
<td align="right" style="font-size:11px;letter-spacing:1px;color:#625d57">ACCOUNT &amp; WORKSPACE</td>
</tr></table></td></tr>
<tr><td style="padding:28px 24px 24px;background:#211f1d;color:#ffffff">
<p style="margin:0 0 12px;font-size:11px;font-weight:700;letter-spacing:2px;color:#ff896f">FENLOW</p>
<h1 style="margin:0;font-family:Georgia,serif;font-size:34px;line-height:1.15;font-weight:400;color:#ffffff">{{.Subject}}</h1>
<table role="presentation" cellspacing="0" cellpadding="0" style="margin-top:20px"><tr>
<td width="48" height="4" style="background:#e9583d;font-size:1px">&nbsp;</td>
<td width="12" style="font-size:1px">&nbsp;</td><td width="24" height="4" style="background:#ff896f;font-size:1px">&nbsp;</td>
</tr></table></td></tr>
<tr><td style="padding:26px 24px;color:#211f1d">
{{range .Paragraphs}}<p style="margin:0 0 16px;font-size:16px;line-height:1.55;overflow-wrap:anywhere">{{.}}</p>{{end}}
{{if .ActionURL}}<table role="presentation" cellspacing="0" cellpadding="0"><tr><td bgcolor="#e9583d" style="border-radius:8px">
<a href="{{.ActionURL}}" style="display:inline-block;padding:14px 22px;color:#171310;text-decoration:none;font-size:15px;font-weight:700">{{.ActionLabel}} &rarr;</a>
</td></tr></table>
<p style="margin:20px 0 8px;font-size:13px;line-height:1.5;color:#625d57">If the button does not work, open this link</p>
<p style="margin:0 0 12px;font-size:13px;line-height:1.5;word-break:break-all"><a href="{{.ActionURL}}" style="color:#aa402d">{{.ActionURL}}</a></p>{{end}}
</td></tr>
<tr><td style="padding:22px 24px;background:#f3f0eb;border-top:3px solid #e9583d;color:#211f1d">
<p style="margin:0 0 4px;font-size:23px;font-weight:700;letter-spacing:-1px">fenlow<span style="color:#aa402d">.</span></p>
<p style="margin:0 0 14px;font-size:13px;line-height:1.5;color:#625d57">Original media, shared simply.</p>
{{if .HomeURL}}<p style="margin:0 0 14px;font-size:13px;line-height:1.8">
<a href="{{.HomeURL}}/product" style="color:#211f1d">Product</a> &nbsp;·&nbsp;
<a href="{{.HomeURL}}/product/sharing" style="color:#211f1d">Sharing</a> &nbsp;·&nbsp;
<a href="{{.HomeURL}}/account-security" style="color:#211f1d">Account security</a></p>{{end}}
<p style="margin:0;font-size:12px;line-height:1.5;color:#625d57">This is a transactional message from Fenlow. If you did not expect it, review your account security.</p>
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
