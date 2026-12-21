package s3

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

func (c *Client) UploadPart(ctx context.Context, key, uploadID string, number int, data []byte) (Part, error) {
	if uploadID == "" || number < 1 || number > 10000 || len(data) == 0 {
		return Part{}, ErrInvalid
	}
	response, err := c.request(ctx, http.MethodPut, key, url.Values{
		"uploadId": {uploadID}, "partNumber": {strconv.Itoa(number)},
	}, string(data))
	if err != nil {
		return Part{}, err
	}
	defer closeResponse(response)
	etag := response.Header.Get("ETag")
	if etag == "" {
		return Part{}, ErrInvalid
	}
	return Part{Number: number, ETag: etag, Size: int64(len(data))}, nil
}
