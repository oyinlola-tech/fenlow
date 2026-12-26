package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var ErrInvalid = errors.New("invalid storage configuration or request")

type StatusError int

func (s StatusError) Error() string { return fmt.Sprintf("storage returned status %d", s) }

var bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
var keyPattern = regexp.MustCompile(`^[a-zA-Z0-9/_-]+$`)

type Client struct {
	endpoint string
	region   string
	bucket   string
	access   string
	secret   string
	http     *http.Client
}

func New(endpoint, region, bucket, access, secret string) (*Client, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil ||
		parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
		region == "" || !bucketPattern.MatchString(bucket) || access == "" || secret == "" {
		return nil, ErrInvalid
	}
	return &Client{
		endpoint: parsed.Scheme + "://" + strings.ToLower(parsed.Host), region: region, bucket: bucket,
		access: access, secret: secret,
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *Client) Bucket() string { return c.bucket }

func (c *Client) objectURL(key string) (*url.URL, error) {
	if !keyPattern.MatchString(key) || strings.HasPrefix(key, "/") || strings.Contains(key, "//") {
		return nil, ErrInvalid
	}
	return url.Parse(c.endpoint + "/" + c.bucket + "/" + key)
}

func (c *Client) request(ctx context.Context, method, key string, query url.Values, body string) (*http.Response, error) {
	target, err := c.objectURL(key)
	if err != nil {
		return nil, err
	}
	target.RawQuery = canonicalQuery(query)
	request, err := http.NewRequestWithContext(ctx, method, target.String(), strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.signRequest(request, body, time.Now())
	if body != "" && method == http.MethodPost {
		request.Header.Set("Content-Type", "application/xml")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("storage request failed: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_ = response.Body.Close()
		return nil, StatusError(response.StatusCode)
	}
	return response, nil
}

func closeResponse(response *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	_ = response.Body.Close()
}
