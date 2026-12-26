package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func mac(key []byte, value string) []byte {
	hash := hmac.New(sha256.New, key)
	_, _ = hash.Write([]byte(value))
	return hash.Sum(nil)
}

func canonicalQuery(values url.Values) string {
	return strings.ReplaceAll(values.Encode(), "+", "%20")
}

func (c *Client) signature(date, timestamp, request string) string {
	scope := date + "/" + c.region + "/s3/aws4_request"
	key := mac([]byte("AWS4"+c.secret), date)
	key = mac(key, c.region)
	key = mac(key, "s3")
	key = mac(key, "aws4_request")
	return hex.EncodeToString(mac(key, "AWS4-HMAC-SHA256\n"+timestamp+"\n"+scope+"\n"+digest(request)))
}

func (c *Client) signRequest(request *http.Request, body string, now time.Time) {
	timestamp := now.UTC().Format("20060102T150405Z")
	date := timestamp[:8]
	payload := digest(body)
	request.Header.Set("X-Amz-Date", timestamp)
	request.Header.Set("X-Amz-Content-Sha256", payload)
	headers := "host:" + request.URL.Host + "\nx-amz-content-sha256:" + payload + "\nx-amz-date:" + timestamp + "\n"
	signed := "host;x-amz-content-sha256;x-amz-date"
	canonical := strings.Join([]string{request.Method, request.URL.EscapedPath(), canonicalQuery(request.URL.Query()), headers, signed, payload}, "\n")
	scope := date + "/" + c.region + "/s3/aws4_request"
	request.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+c.access+"/"+scope+", SignedHeaders="+signed+", Signature="+c.signature(date, timestamp, canonical))
}

func (c *Client) SignPart(key, uploadID string, part int, size int64, expires time.Duration, now time.Time) (string, error) {
	if uploadID == "" || part < 1 || part > 10000 || size <= 0 || expires < time.Second || expires > time.Hour {
		return "", ErrInvalid
	}
	target, err := c.objectURL(key)
	if err != nil {
		return "", err
	}
	timestamp := now.UTC().Format("20060102T150405Z")
	date := timestamp[:8]
	scope := date + "/" + c.region + "/s3/aws4_request"
	query := url.Values{
		"partNumber": {strconv.Itoa(part)}, "uploadId": {uploadID},
		"X-Amz-Algorithm": {"AWS4-HMAC-SHA256"}, "X-Amz-Credential": {c.access + "/" + scope},
		"X-Amz-Date": {timestamp}, "X-Amz-Expires": {strconv.FormatInt(int64(expires/time.Second), 10)},
		"X-Amz-SignedHeaders": {"content-length;host"},
	}
	headers := "content-length:" + strconv.FormatInt(size, 10) + "\nhost:" + target.Host + "\n"
	canonical := strings.Join([]string{"PUT", target.EscapedPath(), canonicalQuery(query), headers, "content-length;host", "UNSIGNED-PAYLOAD"}, "\n")
	query.Set("X-Amz-Signature", c.signature(date, timestamp, canonical))
	target.RawQuery = canonicalQuery(query)
	return target.String(), nil
}

func (c *Client) SignGet(key string, expires time.Duration, now time.Time) (string, error) {
	if expires < time.Second || expires > time.Hour {
		return "", ErrInvalid
	}
	target, err := c.objectURL(key)
	if err != nil {
		return "", err
	}
	timestamp := now.UTC().Format("20060102T150405Z")
	date := timestamp[:8]
	scope := date + "/" + c.region + "/s3/aws4_request"
	query := url.Values{
		"X-Amz-Algorithm": {"AWS4-HMAC-SHA256"}, "X-Amz-Credential": {c.access + "/" + scope},
		"X-Amz-Date": {timestamp}, "X-Amz-Expires": {strconv.FormatInt(int64(expires/time.Second), 10)},
		"X-Amz-SignedHeaders": {"host"},
	}
	headers := "host:" + target.Host + "\n"
	canonical := strings.Join([]string{"GET", target.EscapedPath(), canonicalQuery(query), headers, "host", "UNSIGNED-PAYLOAD"}, "\n")
	query.Set("X-Amz-Signature", c.signature(date, timestamp, canonical))
	target.RawQuery = canonicalQuery(query)
	return target.String(), nil
}
