package jobs

const emailMarkup = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="light">
<title>{{.Subject}}</title>
</head>
<body style="margin:0;padding:0;background-color:#f8f5f0;color:#161618;font-family:Arial,Helvetica,sans-serif">
<div style="display:none;font-size:1px;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;mso-hide:all">{{.Subject}} · Fenlow</div>
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background-color:#f8f5f0">
<tr><td align="center" style="padding:28px 12px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;background-color:#ffffff;border:1px solid #e4d9c8;border-radius:18px">
<tr><td style="padding:16px 20px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-bottom:1px solid #e4d9c8">
<tr><td style="padding:4px 0 16px;font-size:28px;line-height:1;font-weight:700;letter-spacing:-1.7px;color:#161618">fenlow<span style="color:#dd340d">.</span></td>
<td align="right" style="padding:4px 0 16px">
<table role="presentation" cellspacing="0" cellpadding="0"><tr><td style="padding:7px 12px;border:1px solid #e4d9c8;border-radius:20px;background-color:#f8f5f0;font-size:10px;line-height:1.4;letter-spacing:1px;font-weight:700;color:#62584f">{{.Category}}</td></tr></table>
</td></tr></table>
</td></tr>
<tr><td align="center" style="padding:8px 20px 0">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background-color:#feefec;border:1px solid #fabbae;border-radius:14px">
<tr><td align="center" style="padding:30px 18px 8px">
<p style="margin:0 0 12px;font-size:11px;line-height:1.4;font-weight:700;letter-spacing:1.6px;color:#a8280b">FENLOW / {{.Category}}</p>
<h1 style="margin:0;font-family:Georgia,Times New Roman,serif;font-size:32px;line-height:1.18;font-weight:400;color:#161618">{{.Subject}}</h1>
</td></tr>
<tr><td align="center" style="padding:4px 18px 24px;font-size:13px;line-height:1.5;color:#62584f">Your creative workspace</td></tr>
</table>
</td></tr>
<tr><td style="padding:24px 24px 28px;color:#161618">
{{range .Paragraphs}}<p style="margin:0 0 16px;font-size:16px;line-height:1.55;overflow-wrap:anywhere">{{.}}</p>{{end}}
{{if .Code}}<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr><td style="padding:16px 20px;background-color:#f8f5f0;border:1px solid #e4d9c8;border-radius:10px">
<p style="margin:0 0 6px;font-size:12px;font-weight:700;color:#62584f">Verification code</p>
<p style="margin:0;font-family:Courier New,monospace;font-size:26px;font-weight:700;letter-spacing:4px;color:#161618">{{.Code}}</p>
</td></tr></table>{{end}}
{{if .ActionURL}}<table role="presentation" cellspacing="0" cellpadding="0" style="margin-top:20px"><tr><td bgcolor="#dd340d" style="border-radius:8px">
<a href="{{.ActionURL}}" style="display:inline-block;padding:14px 22px;color:#ffffff;text-decoration:none;font-size:15px;font-weight:700">{{.ActionLabel}} &rarr;</a>
</td></tr></table>
<p style="margin:20px 0 6px;font-size:13px;line-height:1.5;color:#62584f">If the button does not work, open this link</p>
<p style="margin:0;font-size:13px;line-height:1.5;word-break:break-all"><a href="{{.ActionURL}}" style="color:#a8280b">{{.ActionURL}}</a></p>{{end}}
</td></tr>
<tr><td style="padding:20px 24px 22px;background-color:#f1ebe2;border-top:1px solid #e4d9c8;border-radius:0 0 18px 18px">
{{if .HomeURL}}<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-bottom:1px solid #d6c9b9"><tr>
<td valign="top" width="33%" style="padding:0 4px 14px 0;font-size:13px;line-height:1.5"><a href="{{.HomeURL}}/product" style="color:#161618;text-decoration:underline">Product</a></td>
<td valign="top" width="33%" style="padding:0 4px 14px 0;font-size:13px;line-height:1.5"><a href="{{.HomeURL}}/product/sharing" style="color:#161618;text-decoration:underline">Sharing</a></td>
<td valign="top" width="34%" style="padding:0 0 14px;font-size:13px;line-height:1.5"><a href="{{.HomeURL}}/account-security" style="color:#161618;text-decoration:underline">Account security</a></td>
</tr></table>{{end}}
<p style="margin:14px 0 4px;font-size:12px;line-height:1.5;color:#62584f">Original media, shared simply.</p>
<p style="margin:0;font-size:48px;line-height:1;font-weight:700;letter-spacing:-3px;color:#161618">fenlow<span style="color:#dd340d">.</span></p>
<p style="margin:14px 0 0;font-size:12px;line-height:1.5;color:#62584f">This is a transactional message from Fenlow. If you did not expect it, review your account security.</p>
</td></tr>
</table>
</td></tr></table>
</body></html>`
