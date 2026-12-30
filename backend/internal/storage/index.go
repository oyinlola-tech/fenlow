package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var ErrInvalid = errors.New("invalid storage configuration or request")

type Part struct {
	Number int    `xml:"PartNumber"`
	ETag   string `xml:"ETag"`
	Size   int64  `xml:"Size"`
}

type Provider interface {
	Bucket() string
	StartMultipart(context.Context, string) (string, error)
	ListParts(context.Context, string, string) ([]Part, error)
	CompleteMultipart(context.Context, string, string, []Part) error
	AbortMultipart(context.Context, string, string) error
	UploadPart(context.Context, string, string, int, []byte) (Part, error)
	SignPart(string, string, int, int64, time.Duration, time.Time) (string, error)
	SignGet(string, time.Duration, time.Time) (string, error)
	Open(context.Context, string) (io.ReadCloser, int64, error)
	ObjectSize(context.Context, string) (int64, error)
	ObjectExists(context.Context, string, int64) bool
	DeleteObject(context.Context, string) error
	PutDerivative(context.Context, string, string, []byte) error
}
