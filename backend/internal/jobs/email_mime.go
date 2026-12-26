package jobs

import (
	"bytes"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
)

func emailMIME(message EmailMessage, webURL string) ([]byte, string, error) {
	html, err := renderEmail(message, webURL)
	if err != nil {
		return nil, "", err
	}
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for _, part := range []struct{ kind, body string }{{"text/plain", message.Body}, {"text/html", html}} {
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
