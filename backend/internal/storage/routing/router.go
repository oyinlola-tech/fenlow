package routing

import (
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/storage/providers/s3"
)

type Router struct {
	primary enums.StorageProvider
	clients map[enums.StorageProvider]*s3.Client
}

func New(primary enums.StorageProvider, r2, b2 *s3.Client) (*Router, error) {
	clients := map[enums.StorageProvider]*s3.Client{
		enums.StorageR2: r2,
		enums.StorageB2: b2,
	}
	if !primary.Valid() || clients[primary] == nil {
		return nil, s3.ErrInvalid
	}
	return &Router{primary: primary, clients: clients}, nil
}

func (r *Router) Primary() (enums.StorageProvider, *s3.Client) {
	return r.primary, r.clients[r.primary]
}

func (r *Router) For(provider enums.StorageProvider, bucket string) (*s3.Client, error) {
	client := r.clients[provider]
	if client == nil || client.Bucket() != bucket {
		return nil, s3.ErrInvalid
	}
	return client, nil
}
