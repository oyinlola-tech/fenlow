package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type Part struct {
	Number int    `xml:"PartNumber"`
	ETag   string `xml:"ETag"`
	Size   int64  `xml:"Size"`
}

func decodeXML(response *http.Response, value any) error {
	defer closeResponse(response)
	return xml.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(value)
}

func (c *Client) StartMultipart(ctx context.Context, key string) (string, error) {
	response, err := c.request(ctx, http.MethodPost, key, url.Values{"uploads": {""}}, "")
	if err != nil {
		return "", err
	}
	var result struct {
		UploadID string `xml:"UploadId"`
	}
	if err := decodeXML(response, &result); err != nil {
		return "", err
	}
	if result.UploadID == "" {
		return "", ErrInvalid
	}
	return result.UploadID, nil
}

func (c *Client) ListParts(ctx context.Context, key, uploadID string) ([]Part, error) {
	if uploadID == "" {
		return nil, ErrInvalid
	}
	var parts []Part
	marker := 0
	for {
		query := url.Values{"uploadId": {uploadID}}
		if marker > 0 {
			query.Set("part-number-marker", strconv.Itoa(marker))
		}
		response, err := c.request(ctx, http.MethodGet, key, query, "")
		if err != nil {
			return nil, err
		}
		var page struct {
			Parts     []Part `xml:"Part"`
			Truncated bool   `xml:"IsTruncated"`
			Next      int    `xml:"NextPartNumberMarker"`
		}
		if err := decodeXML(response, &page); err != nil {
			return nil, err
		}
		parts = append(parts, page.Parts...)
		if len(parts) > 10000 {
			return nil, ErrInvalid
		}
		if !page.Truncated {
			return parts, nil
		}
		if page.Next <= marker {
			return nil, ErrInvalid
		}
		marker = page.Next
	}
}

func (c *Client) CompleteMultipart(ctx context.Context, key, uploadID string, parts []Part) error {
	if uploadID == "" || len(parts) == 0 || len(parts) > 10000 {
		return ErrInvalid
	}
	type completedPart struct {
		Number int    `xml:"PartNumber"`
		ETag   string `xml:"ETag"`
	}
	payload := struct {
		XMLName xml.Name        `xml:"CompleteMultipartUpload"`
		Parts   []completedPart `xml:"Part"`
	}{}
	for i, part := range parts {
		if part.Number != i+1 || part.ETag == "" {
			return ErrInvalid
		}
		payload.Parts = append(payload.Parts, completedPart{Number: part.Number, ETag: part.ETag})
	}
	body, err := xml.Marshal(payload)
	if err != nil {
		return err
	}
	response, err := c.request(ctx, http.MethodPost, key, url.Values{"uploadId": {uploadID}}, string(body))
	if err != nil {
		return err
	}
	var result struct {
		XMLName xml.Name
	}
	if err := decodeXML(response, &result); err != nil {
		return err
	}
	if result.XMLName.Local != "CompleteMultipartUploadResult" {
		return fmt.Errorf("storage did not complete multipart upload")
	}
	return nil
}

func (c *Client) AbortMultipart(ctx context.Context, key, uploadID string) error {
	if uploadID == "" {
		return ErrInvalid
	}
	response, err := c.request(ctx, http.MethodDelete, key, url.Values{"uploadId": {uploadID}}, "")
	if err != nil {
		var status StatusError
		if errors.As(err, &status) && int(status) == http.StatusNotFound {
			return nil
		}
		return err
	}
	closeResponse(response)
	return nil
}

func (c *Client) Open(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	response, err := c.request(ctx, http.MethodGet, key, nil, "")
	if err != nil {
		return nil, 0, err
	}
	return response.Body, response.ContentLength, nil
}

func (c *Client) ObjectSize(ctx context.Context, key string) (int64, error) {
	response, err := c.request(ctx, http.MethodHead, key, nil, "")
	if err != nil {
		return 0, err
	}
	defer closeResponse(response)
	if response.ContentLength < 0 {
		return 0, ErrInvalid
	}
	return response.ContentLength, nil
}

func (c *Client) ObjectExists(ctx context.Context, key string, size int64) bool {
	response, err := c.request(ctx, http.MethodHead, key, nil, "")
	if err != nil {
		return false
	}
	defer closeResponse(response)
	return response.ContentLength == size
}

func (c *Client) DeleteObject(ctx context.Context, key string) error {
	response, err := c.request(ctx, http.MethodDelete, key, nil, "")
	if err != nil {
		return err
	}
	closeResponse(response)
	return nil
}
