package jobs

import (
	"bytes"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"strings"
)

func emailMIME(message EmailMessage, webURL string) ([]byte, string, error) {
	html, err := renderEmail(message, webURL)
	if err != nil {
		return nil, "", err
	}
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	plain := message.Body
	if strings.Contains(plain, "Verification code: ") || strings.Contains(strings.ToLower(message.Subject), "reset your fenlow password") {
		plain += "\n\nIf you request another email and it does not appear in your inbox, check your spam or junk folder."
	}
	for _, part := range []struct{ kind, body string }{{"text/plain", plain}, {"text/html", html}} {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Type", part.kind+"; charset=UTF-8")
		header.Set("Content-Transfer-Encoding", "quoted-printable")
		body, err := writer.CreatePart(header)
		if err != nil {
			return nil, "", err
		}
		encoded := quotedprintable.NewWriter(body)
		if _, err := encoded.Write([]byte(part.body)); err != nil {
			return nil, "", err
		}
		if err := encoded.Close(); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buffer.Bytes(), fmt.Sprintf("multipart/alternative; boundary=%q", writer.Boundary()), nil
}

func emailSubject(value string) string {
	return mime.QEncoding.Encode("UTF-8", value)
}
