package s3

import (
	"context"
	"net/http"
	"strings"
	"time"
)

func (c *Client) PutDerivative(ctx context.Context, key, contentType string, body []byte) error {
	if int64(len(body)) > 16<<20 || len(body) == 0 {
		return ErrInvalid
	}
	target, err := c.objectURL(key)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, target.String(), strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	c.signRequest(request, string(body), time.Now())
	request.Header.Set("Content-Type", contentType)
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer closeResponse(response)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return StatusError(response.StatusCode)
	}
	return nil
}
