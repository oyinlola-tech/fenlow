package commands

import (
	"context"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/storage/providers/s3"
)

type archiveWriter struct {
	ctx    context.Context
	client *s3.Client
	key    string
	upload string
	buffer []byte
	parts  []s3.Part
}

func (w *archiveWriter) Write(data []byte) (int, error) {
	written := 0
	for len(data) > 0 {
		available := int(constants.UploadPartBytes) - len(w.buffer)
		if available > len(data) {
			available = len(data)
		}
		w.buffer = append(w.buffer, data[:available]...)
		data = data[available:]
		written += available
		if len(w.buffer) == int(constants.UploadPartBytes) {
			if err := w.flush(); err != nil {
				return written, err
			}
		}
	}
	return written, nil
}

func (w *archiveWriter) flush() error {
	if len(w.buffer) == 0 {
		return nil
	}
	part, err := w.client.UploadPart(w.ctx, w.key, w.upload, len(w.parts)+1, w.buffer)
	if err != nil {
		return err
	}
	w.parts = append(w.parts, part)
	w.buffer = w.buffer[:0]
	return nil
}

func (w *archiveWriter) complete() (int64, error) {
	if err := w.flush(); err != nil {
		return 0, err
	}
	if err := w.client.CompleteMultipart(w.ctx, w.key, w.upload, w.parts); err != nil {
		return 0, err
	}
	var size int64
	for _, part := range w.parts {
		size += part.Size
	}
	return size, nil
}
