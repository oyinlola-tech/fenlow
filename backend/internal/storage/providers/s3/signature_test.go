package s3

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignedPartBindsSizeAndUpload(t *testing.T) {
	client, err := New("https://example.com", "auto", "private-bucket", "access", "secret")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	first, err := client.SignPart("workspace/staging/file", "upload+/=", 1, 100, time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := client.SignPart("workspace/staging/file", "upload+/=", 1, 101, time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(first)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Query().Get("uploadId") != "upload+/=" || parsed.Query().Get("X-Amz-SignedHeaders") != "content-length;host" {
		t.Fatal("missing signed part parameters")
	}
	if first == second || strings.Contains(first, "secret") {
		t.Fatal("signature does not bind the size or exposes credentials")
	}
	if _, err := client.SignPart("../other", "upload", 1, 100, time.Minute, now); err == nil {
		t.Fatal("invalid object key accepted")
	}
}
