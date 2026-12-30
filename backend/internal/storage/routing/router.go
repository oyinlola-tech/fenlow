package routing

import (
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/storage"
)

type Router struct {
	primary enums.StorageProvider
	clients map[enums.StorageProvider]storage.Provider
}

func New(primary enums.StorageProvider, r2, b2 storage.Provider) (*Router, error) {
	clients := map[enums.StorageProvider]storage.Provider{
		enums.StorageR2: r2,
		enums.StorageB2: b2,
	}
	if !primary.Valid() || clients[primary] == nil {
		return nil, storage.ErrInvalid
	}
	return &Router{primary: primary, clients: clients}, nil
}

func (r *Router) Primary() (enums.StorageProvider, storage.Provider) {
	return r.primary, r.clients[r.primary]
}

func (r *Router) For(provider enums.StorageProvider, bucket string) (storage.Provider, error) {
	client := r.clients[provider]
	if client == nil || client.Bucket() != bucket {
		return nil, storage.ErrInvalid
	}
	return client, nil
}
