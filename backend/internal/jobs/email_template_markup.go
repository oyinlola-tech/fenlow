package jobs

const emailMarkup = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="light"></head>
<body style="margin:0;padding:0;background:#f8f5f0;color:#161618;font-family:Arial,Helvetica,sans-serif">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background:#f8f5f0"><tr>
<td align="center" style="padding:24px 12px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:600px;background:#ffffff;border:1px solid #e4d9c8;border-radius:16px;overflow:hidden">
<tr><td style="padding:20px 28px;border-bottom:1px solid #e4d9c8">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr>
<td style="font-size:27px;line-height:1;font-weight:700;letter-spacing:-1.5px;color:#161618">fenlow<span style="color:#dd340d">.</span></td>
<td align="right" style="font-size:11px;line-height:1.4;letter-spacing:1px;font-weight:700;color:#62584f">{{.Category}}</td>
</tr></table></td></tr>
<tr><td style="padding:0;background:#feefec;border-bottom:1px solid #fabbae">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr><td align="center" style="padding:34px 28px 22px;text-align:center">
<p style="margin:0 0 12px;font-size:11px;line-height:1.4;font-weight:700;letter-spacing:1.8px;color:#a8280b">FENLOW WORKSPACE</p>
<h1 style="margin:0;font-family:Georgia,Times New Roman,serif;font-size:34px;line-height:1.16;font-weight:400;color:#161618">{{.Subject}}</h1>
</td></tr><tr><td style="padding:0 28px 18px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr>
<td width="52%" height="4" style="background:#f25533;font-size:1px">&nbsp;</td>
<td width="3%" style="font-size:1px">&nbsp;</td>
<td width="28%" height="4" style="background:#f79c87;font-size:1px">&nbsp;</td>
<td width="3%" style="font-size:1px">&nbsp;</td>
<td width="14%" height="4" style="background:#fabbae;font-size:1px">&nbsp;</td>
</tr></table></td></tr></table></td></tr>
<tr><td style="padding:28px;color:#161618">
{{range .Paragraphs}}<p style="margin:0 0 16px;font-size:16px;line-height:1.55;overflow-wrap:anywhere">{{.}}</p>{{end}}
{{if .Code}}<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr><td style="padding:16px 20px;background:#f8f5f0;border:1px solid #e4d9c8;border-radius:10px">
<p style="margin:0 0 6px;font-size:12px;font-weight:700;color:#62584f">Verification code</p>
<p style="margin:0;font-family:Courier New,monospace;font-size:26px;font-weight:700;letter-spacing:4px;color:#161618">{{.Code}}</p>
</td></tr></table>{{end}}
{{if .ActionURL}}<table role="presentation" cellspacing="0" cellpadding="0" style="margin-top:20px"><tr><td bgcolor="#dd340d" style="border-radius:8px">
<a href="{{.ActionURL}}" style="display:inline-block;padding:14px 22px;color:#ffffff;text-decoration:none;font-size:15px;font-weight:700">{{.ActionLabel}} &rarr;</a>
</td></tr></table>
<p style="margin:20px 0 6px;font-size:13px;line-height:1.5;color:#62584f">If the button does not work, open this link</p>
<p style="margin:0;font-size:13px;line-height:1.5;word-break:break-all"><a href="{{.ActionURL}}" style="color:#a8280b">{{.ActionURL}}</a></p>{{end}}
</td></tr>
<tr><td style="padding:24px 28px;background:#f8f5f0;border-top:1px solid #e4d9c8">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr>
<td style="font-size:38px;line-height:1;font-weight:700;letter-spacing:-2px;color:#161618">fenlow<span style="color:#dd340d">.</span></td>
</tr></table>
<p style="margin:5px 0 18px;font-size:14px;line-height:1.5;color:#62584f">Original media, shared simply.</p>
{{if .HomeURL}}<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="border-top:1px solid #e4d9c8"><tr>
<td valign="top" width="33%" style="padding:14px 6px 10px 0;font-size:13px;line-height:1.6"><a href="{{.HomeURL}}/product" style="color:#161618;text-decoration:underline">Product</a></td>
<td valign="top" width="33%" style="padding:14px 6px 10px 0;font-size:13px;line-height:1.6"><a href="{{.HomeURL}}/product/sharing" style="color:#161618;text-decoration:underline">Sharing</a></td>
<td valign="top" width="34%" style="padding:14px 0 10px;font-size:13px;line-height:1.6"><a href="{{.HomeURL}}/account-security" style="color:#161618;text-decoration:underline">Account security</a></td>
</tr></table>{{end}}
<p style="margin:12px 0 0;padding-top:12px;border-top:1px solid #e4d9c8;font-size:12px;line-height:1.5;color:#62584f">This is a transactional message from Fenlow. If you did not expect it, review your account security.</p>
</td></tr></table></td></tr></table></body></html>`
